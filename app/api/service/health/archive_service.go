package health

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/zhimma/grove/internal/datatype"
	"github.com/zhimma/grove/internal/model"
	pkgerrors "github.com/zhimma/grove/pkg/errors"
)

// ArchiveService 归档服务
type ArchiveService struct {
	db *gorm.DB
}

// NewArchiveService 创建归档服务
func NewArchiveService(db *gorm.DB) *ArchiveService {
	return &ArchiveService{db: db}
}

// EditConfirmInput 编辑确认输入
type EditConfirmInput struct {
	UserID        string
	DraftID       string
	Title         string
	Category      string
	Summary       string
	OccurredAt    string
	Metrics       []MetricDraft
	ConfirmedData datatype.JSONMap
}

// MetricDraft 指标草稿
type MetricDraft struct {
	Code          string   `json:"code"`
	Name          string   `json:"name"`
	Value         float64  `json:"value"`
	Unit          string   `json:"unit"`
	ReferenceLow  *float64 `json:"reference_low,omitempty"`
	ReferenceHigh *float64 `json:"reference_high,omitempty"`
}

// ListDrafts 列出待确认归档
func (s *ArchiveService) ListDrafts(ctx context.Context, userID string) ([]model.ArchiveDraft, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}
	if userID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	var drafts []model.ArchiveDraft
	if err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&drafts).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return drafts, nil
}

// GetDraft 获取归档草稿详情
func (s *ArchiveService) GetDraft(ctx context.Context, userID, draftID string) (*model.ArchiveDraft, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}

	var draft model.ArchiveDraft
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND id = ?", userID, draftID).
		First(&draft).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, pkgerrors.NotFound().WithMessage("归档草稿不存在")
		}
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return &draft, nil
}

// ConfirmDraft 确认归档
func (s *ArchiveService) ConfirmDraft(ctx context.Context, userID, draftID string) (*model.ArchiveConfirmation, error) {
	draft, err := s.getPendingDraft(ctx, userID, draftID)
	if err != nil {
		return nil, err
	}
	return s.confirmDraftWithData(ctx, draft, "confirmed", draft.DraftData)
}

// EditConfirmDraft 编辑并确认归档
func (s *ArchiveService) EditConfirmDraft(ctx context.Context, input EditConfirmInput) (*model.ArchiveConfirmation, error) {
	draft, err := s.getPendingDraft(ctx, input.UserID, input.DraftID)
	if err != nil {
		return nil, err
	}

	data := input.ConfirmedData
	if data == nil {
		data = datatype.JSONMap{}
	}

	if len(input.Metrics) > 0 {
		metrics := make([]any, 0, len(input.Metrics))
		for _, metric := range input.Metrics {
			metrics = append(metrics, metricToMap(metric))
		}
		data["metrics"] = metrics
	}

	if strings.TrimSpace(input.Title) != "" {
		data["title"] = strings.TrimSpace(input.Title)
		draft.Title = strings.TrimSpace(input.Title)
	}
	if strings.TrimSpace(input.Category) != "" {
		data["category"] = strings.TrimSpace(input.Category)
		draft.Category = strings.TrimSpace(input.Category)
	}
	if strings.TrimSpace(input.Summary) != "" {
		data["summary"] = strings.TrimSpace(input.Summary)
		draft.Summary = strings.TrimSpace(input.Summary)
	}
	if strings.TrimSpace(input.OccurredAt) != "" {
		if occurredAt, err := time.Parse(time.RFC3339, strings.TrimSpace(input.OccurredAt)); err == nil {
			draft.OccurredAt = &occurredAt
			data["occurred_at"] = occurredAt.Format(time.RFC3339)
		}
	}

	draft.EditedData = data
	return s.confirmDraftWithData(ctx, draft, "edited_confirmed", data)
}

// IgnoreDraft 忽略归档
func (s *ArchiveService) IgnoreDraft(ctx context.Context, userID, draftID, reason string) (*model.ArchiveConfirmation, error) {
	draft, err := s.getPendingDraft(ctx, userID, draftID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	var confirmation model.ArchiveConfirmation

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		draft.Status = "ignored"
		draft.IgnoredReason = strings.TrimSpace(reason)
		draft.IgnoredAt = &now
		if err := tx.Save(draft).Error; err != nil {
			return err
		}

		confirmation = model.ArchiveConfirmation{
			UserID:         draft.UserID,
			FamilyMemberID: draft.FamilyMemberID,
			DraftID:        draft.ID,
			Action:         "ignored",
			ConfirmedData:  datatype.JSONMap{"reason": strings.TrimSpace(reason)},
		}
		return tx.Create(&confirmation).Error
	})

	if err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return &confirmation, nil
}

// getPendingDraft 获取待确认的归档草稿
func (s *ArchiveService) getPendingDraft(ctx context.Context, userID, draftID string) (*model.ArchiveDraft, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}
	if userID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	var draft model.ArchiveDraft
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND id = ? AND status = ?", userID, draftID, "pending").
		First(&draft).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, pkgerrors.NotFound().WithMessage("待确认归档草稿不存在")
		}
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return &draft, nil
}

// confirmDraftWithData 确认归档并创建健康记录
func (s *ArchiveService) confirmDraftWithData(ctx context.Context, draft *model.ArchiveDraft, action string, data datatype.JSONMap) (*model.ArchiveConfirmation, error) {
	var confirmation model.ArchiveConfirmation

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 更新草稿状态
		draft.Status = "confirmed"
		if err := tx.Save(draft).Error; err != nil {
			return err
		}

		// 创建健康记录
		record := model.HealthRecord{
			UserID:         draft.UserID,
			FamilyMemberID: draft.FamilyMemberID,
			DraftID:        draft.ID,
			Title:          draft.Title,
			Category:       draft.Category,
			Summary:        draft.Summary,
			Data:           data,
		}
		if draft.OccurredAt != nil {
			record.OccurredAt = *draft.OccurredAt
		}
		if err := tx.Create(&record).Error; err != nil {
			return err
		}

		// 创建确认记录
		confirmation = model.ArchiveConfirmation{
			UserID:         draft.UserID,
			FamilyMemberID: draft.FamilyMemberID,
			DraftID:        draft.ID,
			HealthRecordID: record.ID,
			Action:         action,
			ConfirmedData:  data,
		}
		if err := tx.Create(&confirmation).Error; err != nil {
			return err
		}

		// 创建指标记录（如果有）
		if metrics, ok := data["metrics"].([]any); ok {
			for _, m := range metrics {
				if metricMap, ok := m.(map[string]any); ok {
					s.createMetricRecordFromData(tx, draft, record.ID, metricMap)
				}
			}
		}

		return nil
	})

	if err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}

	return &confirmation, nil
}

// createMetricRecordFromData 从数据创建指标记录
func (s *ArchiveService) createMetricRecordFromData(tx *gorm.DB, draft *model.ArchiveDraft, recordID string, data map[string]any) error {
	code, _ := data["code"].(string)
	if code == "" {
		return nil
	}

	value, _ := data["value"].(float64)
	unit, _ := data["unit"].(string)
	name, _ := data["name"].(string)
	if name == "" {
		name = code
	}

	measuredAt := time.Now()
	if draft.OccurredAt != nil {
		measuredAt = *draft.OccurredAt
	}

	metric := model.HealthMetricRecord{
		UserID:         draft.UserID,
		FamilyMemberID: draft.FamilyMemberID,
		HealthRecordID: recordID,
		MetricCode:     code,
		MetricName:     name,
		Value:          value,
		Unit:           unit,
		MeasuredAt:     measuredAt,
	}

	if refLow, ok := data["reference_low"].(float64); ok {
		metric.ReferenceLow = &refLow
	}
	if refHigh, ok := data["reference_high"].(float64); ok {
		metric.ReferenceHigh = &refHigh
	}

	return tx.Create(&metric).Error
}

// metricToMap 将指标草稿转换为 map
func metricToMap(m MetricDraft) map[string]any {
	result := map[string]any{
		"code":  m.Code,
		"name":  m.Name,
		"value": m.Value,
		"unit":  m.Unit,
	}
	if m.ReferenceLow != nil {
		result["reference_low"] = *m.ReferenceLow
	}
	if m.ReferenceHigh != nil {
		result["reference_high"] = *m.ReferenceHigh
	}
	return result
}

// GetConfirmations 获取确认记录列表
func (s *ArchiveService) GetConfirmations(ctx context.Context, userID string, limit int) ([]model.ArchiveConfirmation, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}
	if userID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	if limit <= 0 {
		limit = 20
	}

	var confirmations []model.ArchiveConfirmation
	if err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&confirmations).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return confirmations, nil
}
