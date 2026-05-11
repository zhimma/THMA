package health

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/zhimma/grove/internal/model"
	pkgerrors "github.com/zhimma/grove/pkg/errors"
)

// ReminderService 提醒服务
type ReminderService struct {
	db *gorm.DB
}

// NewReminderService 创建提醒服务
func NewReminderService(db *gorm.DB) *ReminderService {
	return &ReminderService{db: db}
}

// CreateReminderInput 创建提醒输入
type CreateReminderInput struct {
	UserID         string
	FamilyMemberID string
	ReminderType   string
	Title          string
	Description    string
	ScheduledAt    time.Time
	Frequency      string
	RelatedID      string
	RelatedType    string
}

// ListReminders 列出提醒
func (s *ReminderService) ListReminders(ctx context.Context, userID string) ([]model.Reminder, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}
	if userID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	var reminders []model.Reminder
	if err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("scheduled_at ASC").
		Find(&reminders).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return reminders, nil
}

// GetReminder 获取提醒详情
func (s *ReminderService) GetReminder(ctx context.Context, userID, reminderID string) (*model.Reminder, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}

	var reminder model.Reminder
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND id = ?", userID, reminderID).
		First(&reminder).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, pkgerrors.NotFound().WithMessage("提醒不存在")
		}
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return &reminder, nil
}

// CreateReminder 创建提醒
func (s *ReminderService) CreateReminder(ctx context.Context, input CreateReminderInput) (*model.Reminder, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}
	if input.UserID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	if strings.TrimSpace(input.Title) == "" {
		return nil, pkgerrors.InvalidParams().WithMessage("提醒标题不能为空")
	}

	frequency := strings.TrimSpace(strings.ToLower(input.Frequency))
	if frequency == "" {
		frequency = "once"
	}

	validFrequencies := map[string]bool{
		"once":    true,
		"daily":   true,
		"weekly":  true,
		"monthly": true,
		"yearly":  true,
	}

	if !validFrequencies[frequency] {
		return nil, pkgerrors.InvalidParams().WithMessage("无效的提醒频率")
	}

	reminder := model.Reminder{
		UserID:         input.UserID,
		FamilyMemberID: input.FamilyMemberID,
		ReminderType:   input.ReminderType,
		Title:          strings.TrimSpace(input.Title),
		Description:    strings.TrimSpace(input.Description),
		ScheduledAt:    input.ScheduledAt,
		Frequency:      frequency,
		Status:         "pending",
		RelatedID:      input.RelatedID,
		RelatedType:    input.RelatedType,
	}

	if reminder.ScheduledAt.IsZero() {
		reminder.ScheduledAt = time.Now()
	}

	if err := s.db.WithContext(ctx).Create(&reminder).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}

	return &reminder, nil
}

// CompleteReminder 完成提醒
func (s *ReminderService) CompleteReminder(ctx context.Context, userID, reminderID string) (*model.Reminder, error) {
	reminder, err := s.GetReminder(ctx, userID, reminderID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	updates := map[string]interface{}{
		"status":       "completed",
		"completed_at": now,
	}

	if err := s.db.WithContext(ctx).
		Model(reminder).
		Updates(updates).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}

	reminder.Status = "completed"
	reminder.CompletedAt = &now

	return reminder, nil
}

// CancelReminder 取消提醒
func (s *ReminderService) CancelReminder(ctx context.Context, userID, reminderID string) (*model.Reminder, error) {
	reminder, err := s.GetReminder(ctx, userID, reminderID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	updates := map[string]interface{}{
		"status":       "cancelled",
		"completed_at": now,
	}

	if err := s.db.WithContext(ctx).
		Model(reminder).
		Updates(updates).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}

	reminder.Status = "cancelled"
	reminder.CompletedAt = &now

	return reminder, nil
}

// UpdateReminder 更新提醒
func (s *ReminderService) UpdateReminder(ctx context.Context, userID, reminderID string, input UpdateReminderInput) (*model.Reminder, error) {
	reminder, err := s.GetReminder(ctx, userID, reminderID)
	if err != nil {
		return nil, err
	}

	updates := map[string]interface{}{}

	if strings.TrimSpace(input.Title) != "" {
		updates["title"] = strings.TrimSpace(input.Title)
	}
	if strings.TrimSpace(input.Description) != "" {
		updates["description"] = strings.TrimSpace(input.Description)
	}
	if !input.ScheduledAt.IsZero() {
		updates["scheduled_at"] = input.ScheduledAt
	}
	if input.Frequency != "" {
		updates["frequency"] = input.Frequency
	}

	if len(updates) == 0 {
		return reminder, nil
	}

	if err := s.db.WithContext(ctx).
		Model(reminder).
		Updates(updates).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}

	return s.GetReminder(ctx, userID, reminderID)
}

// UpdateReminderInput 更新提醒输入
type UpdateReminderInput struct {
	Title       string
	Description string
	ScheduledAt time.Time
	Frequency   string
}

// GetPendingReminders 获取待处理的提醒
func (s *ReminderService) GetPendingReminders(ctx context.Context, userID string) ([]model.Reminder, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}
	if userID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	var reminders []model.Reminder
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND status = ?", userID, "pending").
		Order("scheduled_at ASC").
		Find(&reminders).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return reminders, nil
}

// GetDueReminders 获取到期提醒
func (s *ReminderService) GetDueReminders(ctx context.Context, userID string) ([]model.Reminder, error) {
	if s.db == nil {
		return nil, pkgerrors.ServiceUnavailable().WithMessage("数据库未配置")
	}
	if userID == "" {
		return nil, pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}

	now := time.Now()
	var reminders []model.Reminder
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND status = ? AND scheduled_at <= ?", userID, "pending", now).
		Order("scheduled_at ASC").
		Find(&reminders).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return reminders, nil
}