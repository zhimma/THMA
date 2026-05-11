package health

import (
	"context"
	"sort"
	"time"

	"gorm.io/gorm"

	"github.com/zhimma/grove/internal/datatype"
	"github.com/zhimma/grove/internal/model"
	pkgerrors "github.com/zhimma/grove/pkg/errors"
)

// RecordService 健康档案服务
type RecordService struct {
	db *gorm.DB
}

// NewRecordService 创建档案服务
func NewRecordService(db *gorm.DB) *RecordService {
	return &RecordService{db: db}
}

// CreateHealthRecordInput 创建健康记录输入
type CreateHealthRecordInput struct {
	UserID         string
	FamilyMemberID string
	Title          string
	Category       string
	Summary        string
	OccurredAt     string
	Data           datatype.JSONMap
	Metrics        []MetricDraft
}

// ListRecords 列出健康档案
func (s *RecordService) ListRecords(ctx context.Context, userID string) ([]model.HealthRecord, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}
	if userID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	var records []model.HealthRecord
	if err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&records).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return records, nil
}

// CreateHealthRecord 创建健康记录
func (s *RecordService) CreateHealthRecord(ctx context.Context, input CreateHealthRecordInput) (*model.HealthRecord, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}
	if input.UserID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	record := model.HealthRecord{
		UserID:         input.UserID,
		FamilyMemberID: input.FamilyMemberID,
		Title:          input.Title,
		Category:       input.Category,
		Summary:        input.Summary,
		Data:           input.Data,
	}

	if input.OccurredAt != "" {
		if t, err := time.Parse(time.RFC3339, input.OccurredAt); err == nil {
			record.OccurredAt = t
		}
	}

	if err := s.db.WithContext(ctx).Create(&record).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}

	// 创建关联的指标记录
	if len(input.Metrics) > 0 {
		for _, metric := range input.Metrics {
			s.createMetricRecord(ctx, &record, metric)
		}
	}

	return &record, nil
}

// GetRecord 获取健康记录详情
func (s *RecordService) GetRecord(ctx context.Context, userID, id string) (*model.HealthRecord, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}

	var record model.HealthRecord
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND id = ?", userID, id).
		First(&record).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, pkgerrors.NotFound().WithMessage("健康记录不存在")
		}
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return &record, nil
}

// GetRecordWithMetrics 获取健康记录及其指标
func (s *RecordService) GetRecordWithMetrics(ctx context.Context, userID, id string) (*model.HealthRecord, []model.HealthMetricRecord, error) {
	record, err := s.GetRecord(ctx, userID, id)
	if err != nil {
		return nil, nil, err
	}

	var metrics []model.HealthMetricRecord
	if err := s.db.WithContext(ctx).
		Where("health_record_id = ?", id).
		Find(&metrics).Error; err != nil {
		return nil, nil, pkgerrors.Internal().WithCause(err)
	}

	return record, metrics, nil
}

// DeleteRecord 删除健康记录
func (s *RecordService) DeleteRecord(ctx context.Context, userID, id string) error {
	if s.db == nil {
		return pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}

	var record model.HealthRecord
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND id = ?", userID, id).
		First(&record).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return pkgerrors.NotFound().WithMessage("健康记录不存在")
		}
		return pkgerrors.Internal().WithCause(err)
	}

	// 软删除
	if err := s.db.WithContext(ctx).Delete(&record).Error; err != nil {
		return pkgerrors.Internal().WithCause(err)
	}

	return nil
}

// createMetricRecord 创建指标记录
func (s *RecordService) createMetricRecord(ctx context.Context, record *model.HealthRecord, metric MetricDraft) error {
	metricRecord := model.HealthMetricRecord{
		UserID:         record.UserID,
		FamilyMemberID: record.FamilyMemberID,
		HealthRecordID: record.ID,
		MetricCode:     metric.Code,
		MetricName:     metric.Name,
		Value:          metric.Value,
		Unit:           metric.Unit,
		MeasuredAt:     record.OccurredAt,
	}

	if metric.ReferenceLow != nil {
		metricRecord.ReferenceLow = metric.ReferenceLow
	}
	if metric.ReferenceHigh != nil {
		metricRecord.ReferenceHigh = metric.ReferenceHigh
	}

	return s.db.WithContext(ctx).Create(&metricRecord).Error
}

// ListTimeline 获取健康时间轴
func (s *RecordService) ListTimeline(ctx context.Context, userID string) ([]model.HealthTimelineEvent, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}
	if userID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	var events []model.HealthTimelineEvent
	if err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("event_time DESC").
		Find(&events).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return events, nil
}

// MetricTrend 查询指标趋势
func (s *RecordService) MetricTrend(ctx context.Context, userID, metricCode string) ([]model.HealthMetricRecord, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}
	if userID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	var records []model.HealthMetricRecord
	query := s.db.WithContext(ctx).
		Where("user_id = ? AND metric_code = ?", userID, metricCode).
		Order("measured_at DESC")

	if err := query.Find(&records).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return records, nil
}

// GetLatestMetrics 获取用户最新的各指标值
func (s *RecordService) GetLatestMetrics(ctx context.Context, userID string, metricCodes []string) (map[string]model.HealthMetricRecord, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}
	if userID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	result := make(map[string]model.HealthMetricRecord)

	for _, code := range metricCodes {
		var record model.HealthMetricRecord
		if err := s.db.WithContext(ctx).
			Where("user_id = ? AND metric_code = ?", userID, code).
			Order("measured_at DESC").
			First(&record).Error; err != nil {
			if err != gorm.ErrRecordNotFound {
				return nil, pkgerrors.Internal().WithCause(err)
			}
			continue
		}
		result[code] = record
	}

	return result, nil
}

// GetMetricStatistics 获取指标统计信息
func (s *RecordService) GetMetricStatistics(ctx context.Context, userID, metricCode string, days int) (*MetricStatistics, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}
	if userID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	since := time.Now().AddDate(0, 0, -days)

	var records []model.HealthMetricRecord
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND metric_code = ? AND measured_at >= ?", userID, metricCode, since).
		Order("measured_at ASC").
		Find(&records).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}

	if len(records) == 0 {
		return &MetricStatistics{
			Count:    0,
			HasData:  false,
			TimeSpan: days,
		}, nil
	}

	// 计算统计值
	var sum, min, max float64
	min = records[0].Value
	max = records[0].Value

	for _, r := range records {
		sum += r.Value
		if r.Value < min {
			min = r.Value
		}
		if r.Value > max {
			max = r.Value
		}
	}

	avg := sum / float64(len(records))

	// 计算趋势
	trend := "stable"
	if len(records) >= 2 {
		first := records[0].Value
		last := records[len(records)-1].Value
		change := last - first
		if change > avg*0.1 {
			trend = "increasing"
		} else if change < -avg*0.1 {
			trend = "decreasing"
		}
	}

	return &MetricStatistics{
		Count:     len(records),
		HasData:   true,
		Latest:    records[len(records)-1],
		First:     records[0],
		Min:       min,
		Max:       max,
		Avg:       avg,
		Trend:     trend,
		TimeSpan:  days,
		TimeRange: []time.Time{records[0].MeasuredAt, records[len(records)-1].MeasuredAt},
	}, nil
}

// MetricStatistics 指标统计
type MetricStatistics struct {
	Count     int                    `json:"count"`
	HasData   bool                   `json:"has_data"`
	Latest    model.HealthMetricRecord `json:"latest"`
	First     model.HealthMetricRecord `json:"first"`
	Min       float64                `json:"min"`
	Max       float64                `json:"max"`
	Avg       float64                `json:"avg"`
	Trend     string                 `json:"trend"`
	TimeSpan  int                    `json:"time_span_days"`
	TimeRange []time.Time            `json:"time_range"`
}

// DashboardData 仪表盘数据
func (s *RecordService) DashboardData(ctx context.Context, userID string) (*DashboardSummary, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}
	if userID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	summary := &DashboardSummary{
		UserID: userID,
	}

	// 获取档案总数
	var recordCount int64
	s.db.WithContext(ctx).Model(&model.HealthRecord{}).Where("user_id = ?", userID).Count(&recordCount)
	summary.RecordCount = int(recordCount)

	// 获取指标记录数
	var metricCount int64
	s.db.WithContext(ctx).Model(&model.HealthMetricRecord{}).Where("user_id = ?", userID).Count(&metricCount)
	summary.MetricCount = int(metricCount)

	// 获取最新指标值
	commonMetrics := []string{"blood_pressure", "glucose", "weight", "heart_rate", "uric_acid"}
	latestMetrics, _ := s.GetLatestMetrics(ctx, userID, commonMetrics)
	summary.LatestMetrics = latestMetrics

	// 获取待确认归档数
	var pendingDrafts int64
	s.db.WithContext(ctx).Model(&model.ArchiveDraft{}).Where("user_id = ? AND status = ?", userID, "pending").Count(&pendingDrafts)
	summary.PendingDrafts = int(pendingDrafts)

	// 获取开放风险数
	var openRiskCount int64
	s.db.WithContext(ctx).Model(&model.RiskAlert{}).Where("user_id = ? AND status = ?", userID, "open").Count(&openRiskCount)
	summary.OpenRiskCount = int(openRiskCount)

	// 获取最近确认记录
	var confirmations []model.ArchiveConfirmation
	s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(10).
		Find(&confirmations)
	summary.Confirmations = confirmations

	return summary, nil
}

// DashboardSummary 仪表盘摘要
type DashboardSummary struct {
	UserID         string                              `json:"user_id"`
	RecordCount    int                                 `json:"record_count"`
	MetricCount    int                                 `json:"metric_count"`
	PendingDrafts  int                                 `json:"pending_drafts"`
	OpenRiskCount  int                                 `json:"open_risk_count"`
	LatestMetrics  map[string]model.HealthMetricRecord `json:"latest_metrics"`
	Confirmations  []model.ArchiveConfirmation         `json:"confirmations"`
}

// SortRecordsByTime 按时间排序记录
func SortRecordsByTime(records []model.HealthRecord, ascending bool) {
	sort.Slice(records, func(i, j int) bool {
		// 使用零值时间判断
		iZero := records[i].OccurredAt.IsZero()
		jZero := records[j].OccurredAt.IsZero()

		if iZero && jZero {
			return records[i].CreatedAt.Before(records[j].CreatedAt)
		}
		if iZero {
			return false
		}
		if jZero {
			return true
		}
		if ascending {
			return records[i].OccurredAt.Before(records[j].OccurredAt)
		}
		return records[i].OccurredAt.After(records[j].OccurredAt)
	})
}
