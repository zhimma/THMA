package health

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/zhimma/grove/internal/model"
	pkgerrors "github.com/zhimma/grove/pkg/errors"
)

// RiskService 风险警报服务
type RiskService struct {
	db *gorm.DB
}

// NewRiskService 创建风险服务
func NewRiskService(db *gorm.DB) *RiskService {
	return &RiskService{db: db}
}

// ListRisks 列出风险警报
func (s *RiskService) ListRisks(ctx context.Context, userID string) ([]model.RiskAlert, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}
	if userID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	var alerts []model.RiskAlert
	if err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("triggered_at DESC").
		Find(&alerts).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return alerts, nil
}

// GetRisk 获取风险警报详情
func (s *RiskService) GetRisk(ctx context.Context, userID, riskID string) (*model.RiskAlert, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}

	var alert model.RiskAlert
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND id = ?", userID, riskID).
		First(&alert).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, pkgerrors.NotFound().WithMessage("风险警报不存在")
		}
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return &alert, nil
}

// HandleRisk 处理风险警报
func (s *RiskService) HandleRisk(ctx context.Context, userID, riskID, status string) (*model.RiskAlert, error) {
	alert, err := s.GetRisk(ctx, userID, riskID)
	if err != nil {
		return nil, err
	}

	validStatuses := map[string]bool{
		"open":      true,
		"acknowledged": true,
		"resolved":  true,
		"dismissed": true,
	}

	status = strings.TrimSpace(strings.ToLower(status))
	if status == "" {
		status = "acknowledged"
	}

	if !validStatuses[status] {
		return nil, pkgerrors.InvalidParams().WithMessage("无效的风险状态")
	}

	now := time.Now()
	updates := map[string]interface{}{
		"status": status,
	}

	if status == "resolved" || status == "dismissed" {
		updates["resolved_at"] = now
	}

	if err := s.db.WithContext(ctx).
		Model(alert).
		Updates(updates).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}

	alert.Status = status
	if status == "resolved" || status == "dismissed" {
		alert.ResolvedAt = &now
	}

	return alert, nil
}

// CreateRisk 创建风险警报
func (s *RiskService) CreateRisk(ctx context.Context, input CreateRiskInput) (*model.RiskAlert, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}
	if input.UserID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	alert := model.RiskAlert{
		UserID:         input.UserID,
		FamilyMemberID: input.FamilyMemberID,
		HealthRecordID: input.HealthRecordID,
		MetricRecordID: input.MetricRecordID,
		RiskType:       input.RiskType,
		Severity:       input.Severity,
		Title:          input.Title,
		Description:    input.Description,
		Status:         "open",
		TriggeredAt:    time.Now(),
	}

	if err := s.db.WithContext(ctx).Create(&alert).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}

	return &alert, nil
}

// CreateRiskInput 创建风险输入
type CreateRiskInput struct {
	UserID         string
	FamilyMemberID string
	HealthRecordID string
	MetricRecordID string
	RiskType       string
	Severity       string
	Title          string
	Description    string
}

// GetActiveRisks 获取活跃风险警报
func (s *RiskService) GetActiveRisks(ctx context.Context, userID string) ([]model.RiskAlert, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}
	if userID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	var alerts []model.RiskAlert
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND status IN ?", userID, []string{"open", "acknowledged"}).
		Order("severity DESC, triggered_at DESC").
		Find(&alerts).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return alerts, nil
}

// GetRiskStatistics 获取风险统计
func (s *RiskService) GetRiskStatistics(ctx context.Context, userID string) (*RiskStatistics, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}
	if userID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	stats := &RiskStatistics{UserID: userID}

	var openCount, resolvedCount, dismissedCount int64
	s.db.WithContext(ctx).Model(&model.RiskAlert{}).Where("user_id = ? AND status = ?", userID, "open").Count(&openCount)
	s.db.WithContext(ctx).Model(&model.RiskAlert{}).Where("user_id = ? AND status = ?", userID, "resolved").Count(&resolvedCount)
	s.db.WithContext(ctx).Model(&model.RiskAlert{}).Where("user_id = ? AND status = ?", userID, "dismissed").Count(&dismissedCount)

	stats.OpenCount = int(openCount)
	stats.ResolvedCount = int(resolvedCount)
	stats.DismissedCount = int(dismissedCount)
	stats.TotalCount = stats.OpenCount + stats.ResolvedCount + stats.DismissedCount

	return stats, nil
}

// RiskStatistics 风险统计
type RiskStatistics struct {
	UserID        string `json:"user_id"`
	TotalCount    int    `json:"total_count"`
	OpenCount     int    `json:"open_count"`
	ResolvedCount int    `json:"resolved_count"`
	DismissedCount int   `json:"dismissed_count"`
}