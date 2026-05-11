package contextengine

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/zhimma/grove/internal/model"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

func (s *Service) Build(ctx context.Context, userID string, familyMemberID string) (*ContextSnapshot, error) {
	if s.db == nil {
		return nil, fmt.Errorf("database not configured")
	}

	snapshot := &ContextSnapshot{
		UserID:         userID,
		FamilyMemberID: familyMemberID,
	}

	if err := s.loadUserProfile(ctx, snapshot); err != nil {
		return nil, err
	}

	if err := s.loadRecentMetrics(ctx, snapshot); err != nil {
		return nil, err
	}

	if err := s.loadActiveAlerts(ctx, snapshot); err != nil {
		return nil, err
	}

	if err := s.loadRecentRecords(ctx, snapshot); err != nil {
		return nil, err
	}

	if err := s.loadHealthMemory(ctx, snapshot); err != nil {
		return nil, err
	}

	return snapshot, nil
}

func (s *Service) loadUserProfile(ctx context.Context, snapshot *ContextSnapshot) error {
	var profile model.UserPhoneProfile
	if err := s.db.WithContext(ctx).Where("user_id = ?", snapshot.UserID).First(&profile).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		return err
	}
	snapshot.UserProfile = &UserProfile{
		UserID:    profile.UserID,
		Phone:     profile.Phone,
		Nickname:  profile.Nickname,
		AvatarURL: profile.AvatarURL,
	}
	return nil
}

func (s *Service) loadRecentMetrics(ctx context.Context, snapshot *ContextSnapshot) error {
	var metrics []model.HealthMetricRecord
	query := s.db.WithContext(ctx).
		Where("user_id = ?", snapshot.UserID).
		Where("measured_at >= ?", time.Now().AddDate(0, -3, 0)).
		Order("measured_at DESC")

	if snapshot.FamilyMemberID != "" {
		query = query.Where("family_member_id = ?", snapshot.FamilyMemberID)
	}

	if err := query.Limit(20).Find(&metrics).Error; err != nil {
		return err
	}

	snapshot.RecentMetrics = make([]MetricSummary, 0, len(metrics))
	for _, m := range metrics {
		snapshot.RecentMetrics = append(snapshot.RecentMetrics, MetricSummary{
			MetricCode: m.MetricCode,
			MetricName: m.MetricName,
			Value:      m.Value,
			Unit:       m.Unit,
			Status:     m.Status,
			MeasuredAt: m.MeasuredAt,
		})
	}
	return nil
}

func (s *Service) loadActiveAlerts(ctx context.Context, snapshot *ContextSnapshot) error {
	var alerts []model.RiskAlert
	query := s.db.WithContext(ctx).
		Where("user_id = ? AND status = ?", snapshot.UserID, "open").
		Order("triggered_at DESC")

	if snapshot.FamilyMemberID != "" {
		query = query.Where("family_member_id = ?", snapshot.FamilyMemberID)
	}

	if err := query.Limit(10).Find(&alerts).Error; err != nil {
		return err
	}

	snapshot.ActiveAlerts = make([]AlertSummary, 0, len(alerts))
	for _, a := range alerts {
		snapshot.ActiveAlerts = append(snapshot.ActiveAlerts, AlertSummary{
			RiskType:    a.RiskType,
			Severity:    a.Severity,
			Title:       a.Title,
			Description: a.Description,
			TriggeredAt: a.TriggeredAt,
		})
	}
	return nil
}

func (s *Service) loadRecentRecords(ctx context.Context, snapshot *ContextSnapshot) error {
	var records []model.HealthRecord
	query := s.db.WithContext(ctx).
		Where("user_id = ?", snapshot.UserID).
		Order("occurred_at DESC")

	if snapshot.FamilyMemberID != "" {
		query = query.Where("family_member_id = ?", snapshot.FamilyMemberID)
	}

	if err := query.Limit(10).Find(&records).Error; err != nil {
		return err
	}

	snapshot.RecentRecords = make([]RecordSummary, 0, len(records))
	for _, r := range records {
		snapshot.RecentRecords = append(snapshot.RecentRecords, RecordSummary{
			ID:       r.ID,
			Title:    r.Title,
			Category: r.Category,
			Summary:  r.Summary,
		})
	}
	return nil
}

func (s *Service) loadHealthMemory(ctx context.Context, snapshot *ContextSnapshot) error {
	var memories []model.HealthMemoryItem
	query := s.db.WithContext(ctx).
		Where("user_id = ? AND status = ?", snapshot.UserID, "active").
		Order("created_at DESC")

	if snapshot.FamilyMemberID != "" {
		query = query.Where("family_member_id = ?", snapshot.FamilyMemberID)
	}

	if err := query.Limit(10).Find(&memories).Error; err != nil {
		return err
	}

	snapshot.MemoryItems = make([]MemoryItem, 0, len(memories))
	for _, m := range memories {
		snapshot.MemoryItems = append(snapshot.MemoryItems, MemoryItem{
			MemoryType: m.MemoryType,
			Content:    m.Content,
			Confidence: m.Confidence,
		})
	}
	return nil
}

type ContextSnapshot struct {
	UserID         string          `json:"user_id"`
	FamilyMemberID string          `json:"family_member_id"`
	UserProfile    *UserProfile    `json:"user_profile,omitempty"`
	RecentMetrics  []MetricSummary `json:"recent_metrics"`
	ActiveAlerts   []AlertSummary  `json:"active_alerts"`
	RecentRecords  []RecordSummary `json:"recent_records"`
	MemoryItems    []MemoryItem    `json:"memory_items"`
}

type UserProfile struct {
	UserID    string `json:"user_id"`
	Phone     string `json:"phone"`
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
}

type MetricSummary struct {
	MetricCode string    `json:"metric_code"`
	MetricName string    `json:"metric_name"`
	Value      float64   `json:"value"`
	Unit       string    `json:"unit"`
	Status     string    `json:"status"`
	MeasuredAt time.Time `json:"measured_at"`
}

type AlertSummary struct {
	RiskType    string    `json:"risk_type"`
	Severity    string    `json:"severity"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	TriggeredAt time.Time `json:"triggered_at"`
}

type RecordSummary struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Category string `json:"category"`
	Summary  string `json:"summary"`
}

type MemoryItem struct {
	MemoryType string  `json:"memory_type"`
	Content    string  `json:"content"`
	Confidence float64 `json:"confidence"`
}