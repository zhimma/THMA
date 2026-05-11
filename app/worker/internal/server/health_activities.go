package server

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/zhimma/grove/app/api/service/health"
	"github.com/zhimma/grove/internal/config"
	"github.com/zhimma/grove/internal/healthai/memory"
	"github.com/zhimma/grove/internal/healthai/modelgateway"
	"github.com/zhimma/grove/internal/healthai/riskengine"
	"github.com/zhimma/grove/internal/healthai/temporalworker"
	"github.com/zhimma/grove/internal/model"
	"github.com/zhimma/grove/pkg/logger"
	"github.com/zhimma/grove/pkg/storage"
)

type healthActivities struct {
	db           *gorm.DB
	storage      *storage.Manager
	modelGateway modelgateway.Gateway
	cfg          *config.Config
}

func newHealthActivities(db *gorm.DB, storageManager *storage.Manager, gateway modelgateway.Gateway, cfg *config.Config) temporalworker.Activities {
	return &healthActivities{db: db, storage: storageManager, modelGateway: gateway, cfg: cfg}
}

func (a *healthActivities) AnalyzeReport(ctx context.Context, input temporalworker.ReportAnalysisWorkflowInput) error {
	if a.db == nil {
		return fmt.Errorf("health temporal activity: database is not configured")
	}

	// 使用新的 MaterialService
	materialSvc := health.NewMaterialService(a.db, a.storage, nil)
	material, err := materialSvc.ReparseMaterial(ctx, input.UserID, input.MaterialID)
	if err != nil {
		return fmt.Errorf("failed to reparse material: %w", err)
	}

	logger.Info().
		Str("user_id", input.UserID).
		Str("material_id", input.MaterialID).
		Str("status", material.ParseStatus).
		Msg("AnalyzeReport: material reparse triggered")

	return nil
}

func (a *healthActivities) ConfirmArchive(ctx context.Context, input temporalworker.ArchiveConfirmWorkflowInput) (temporalworker.ArchiveConfirmActivityResult, error) {
	if a.db == nil {
		return temporalworker.ArchiveConfirmActivityResult{}, fmt.Errorf("health temporal activity: database is not configured")
	}

	// 使用新的 ArchiveService
	archiveSvc := health.NewArchiveService(a.db)
	confirmation, err := archiveSvc.ConfirmDraft(ctx, input.UserID, input.DraftID)
	if err != nil {
		return temporalworker.ArchiveConfirmActivityResult{}, err
	}

	return temporalworker.ArchiveConfirmActivityResult{
		UserID:         confirmation.UserID,
		FamilyMemberID: confirmation.FamilyMemberID,
		HealthRecordID: confirmation.HealthRecordID,
	}, nil
}

func (a *healthActivities) EvaluateRisk(ctx context.Context, input temporalworker.RiskEvaluateWorkflowInput) error {
	if a.db == nil {
		return fmt.Errorf("health temporal activity: database is not configured")
	}

	now := time.Now()
	lookbackDays := 30
	startDate := now.AddDate(0, 0, -lookbackDays)

	var metrics []model.HealthMetricRecord
	query := a.db.WithContext(ctx).
		Where("user_id = ?", input.UserID).
		Where("measured_at >= ?", startDate).
		Order("measured_at DESC")
	if input.FamilyMemberID != "" {
		query = query.Where("family_member_id = ?", input.FamilyMemberID)
	}
	if err := query.Find(&metrics).Error; err != nil {
		return fmt.Errorf("failed to query health metrics: %w", err)
	}

	if len(metrics) == 0 {
		logger.Info().Str("user_id", input.UserID).Int("lookback_days", lookbackDays).Msg("EvaluateRisk: no metrics found for user")
		return nil
	}

	metricInputs := make([]riskengine.MetricInput, len(metrics))
	for i, m := range metrics {
		metricInputs[i] = riskengine.MetricInput{
			MetricCode: m.MetricCode,
			MetricName: m.MetricName,
			Value:      m.Value,
			Unit:       m.Unit,
			MeasuredAt: m.MeasuredAt.Format("2006-01-02"),
		}
	}

	engine := riskengine.NewEngine()
	result := engine.Evaluate(metricInputs)

	if !result.HasRisk {
		logger.Info().Str("user_id", input.UserID).Int("metrics_count", len(metrics)).Msg("EvaluateRisk: no risk detected")
		return nil
	}

	// 使用新的 RiskService 创建风险警报
	riskSvc := health.NewRiskService(a.db)

	for _, alert := range result.Alerts {
		// 检查是否已存在相同类型的风险
		var existingAlert model.RiskAlert
		err := a.db.WithContext(ctx).
			Where("user_id = ?", input.UserID).
			Where("risk_type = ?", alert.RiskType).
			Where("status = ?", "open").
			First(&existingAlert).Error

		if err == nil {
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("failed to check existing alerts: %w", err)
		}

		metricRecordID := ""
		if alert.TriggeredBy.MetricCode != "" {
			for _, m := range metrics {
				if m.MetricCode == alert.TriggeredBy.MetricCode {
					metricRecordID = m.ID
					break
				}
			}
		}

		_, err = riskSvc.CreateRisk(ctx, health.CreateRiskInput{
			UserID:         input.UserID,
			FamilyMemberID: input.FamilyMemberID,
			MetricRecordID: metricRecordID,
			RiskType:       alert.RiskType,
			Severity:       string(alert.Severity),
			Title:          alert.Title,
			Description:    alert.Description,
		})
		if err != nil {
			return fmt.Errorf("failed to create risk alert: %w", err)
		}

		logger.Info().
			Str("user_id", input.UserID).
			Str("risk_type", alert.RiskType).
			Str("severity", string(alert.Severity)).
			Msg("EvaluateRisk: created risk alert")
	}

	return nil
}

func (a *healthActivities) UpdateMemory(ctx context.Context, input temporalworker.MemoryUpdateWorkflowInput) error {
	if a.db == nil {
		return fmt.Errorf("health temporal activity: database is not configured")
	}
	if input.SourceType != "health_record" || input.SourceID == "" {
		return nil
	}

	var record model.HealthRecord
	if err := a.db.WithContext(ctx).
		Where("user_id = ? AND id = ?", input.UserID, input.SourceID).
		First(&record).Error; err != nil {
		return err
	}
	if record.Summary == "" {
		return nil
	}

	var existingActive int64
	if err := a.db.WithContext(ctx).
		Model(&model.HealthMemoryItem{}).
		Where("user_id = ? AND source_type = ? AND source_id = ? AND status = ?", record.UserID, "health_record", record.ID, "active").
		Count(&existingActive).Error; err != nil {
		return err
	}
	if existingActive > 0 {
		return nil
	}

	return memory.NewService(a.db).CreateCandidate(ctx, memory.Candidate{
		UserID:         record.UserID,
		FamilyMemberID: record.FamilyMemberID,
		MemoryType:     memory.MemorySummary,
		Content:        record.Summary,
		SourceType:     "health_record",
		SourceID:       record.ID,
		Confidence:     1,
	})
}

func (a *healthActivities) SendReminder(ctx context.Context, input temporalworker.ReminderWorkflowInput) error {
	if a.db == nil {
		return fmt.Errorf("health temporal activity: database is not configured")
	}

	logger.Info().
		Str("trace_id", input.TraceID).
		Str("user_id", input.UserID).
		Str("rule_id", input.RuleID).
		Msg("SendReminder: reminder triggered")

	return nil
}

func (a *healthActivities) GeneratePeriodicReport(ctx context.Context, input temporalworker.PeriodicReportWorkflowInput) error {
	if a.db == nil {
		return fmt.Errorf("health temporal activity: database is not configured")
	}

	now := time.Now()
	lookbackDays := 30
	startDate := now.AddDate(0, 0, -lookbackDays)

	var records []model.HealthRecord
	query := a.db.WithContext(ctx).
		Where("user_id = ?", input.UserID).
		Where("occurred_at >= ?", startDate).
		Order("occurred_at DESC")
	if input.FamilyMemberID != "" {
		query = query.Where("family_member_id = ?", input.FamilyMemberID)
	}
	if err := query.Limit(50).Find(&records).Error; err != nil {
		return fmt.Errorf("failed to query health records: %w", err)
	}

	var metrics []model.HealthMetricRecord
	metricQuery := a.db.WithContext(ctx).
		Where("user_id = ?", input.UserID).
		Where("measured_at >= ?", startDate).
		Order("measured_at DESC")
	if input.FamilyMemberID != "" {
		metricQuery = metricQuery.Where("family_member_id = ?", input.FamilyMemberID)
	}
	if err := metricQuery.Limit(100).Find(&metrics).Error; err != nil {
		return fmt.Errorf("failed to query health metrics: %w", err)
	}

	var alerts []model.RiskAlert
	alertQuery := a.db.WithContext(ctx).
		Where("user_id = ?", input.UserID).
		Where("triggered_at >= ?", startDate).
		Order("triggered_at DESC")
	if input.FamilyMemberID != "" {
		alertQuery = alertQuery.Where("family_member_id = ?", input.FamilyMemberID)
	}
	if err := alertQuery.Find(&alerts).Error; err != nil {
		return fmt.Errorf("failed to query risk alerts: %w", err)
	}

	reportSummary := fmt.Sprintf("健康周期报告摘要：\n- 健康记录: %d 条\n- 指标记录: %d 条\n- 风险预警: %d 条\n生成时间: %s",
		len(records), len(metrics), len(alerts), now.Format("2006-01-02"))

	logger.Info().
		Str("trace_id", input.TraceID).
		Str("user_id", input.UserID).
		Str("family_member_id", input.FamilyMemberID).
		Int("records_count", len(records)).
		Int("metrics_count", len(metrics)).
		Int("alerts_count", len(alerts)).
		Str("report_summary", reportSummary).
		Msg("GeneratePeriodicReport: report generated")

	return nil
}