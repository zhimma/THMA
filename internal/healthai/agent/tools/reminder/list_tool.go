package reminder

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/zhimma/grove/internal/healthai/agent/core"
	"github.com/zhimma/grove/internal/healthai/agent/tools"
	"github.com/zhimma/grove/internal/model"
)

// ListTool 列出提醒工具
type ListTool struct {
	db *gorm.DB
}

// NewListTool 创建列出提醒工具
func NewListTool(db *gorm.DB) *ListTool {
	return &ListTool{db: db}
}

// Name 返回工具名称
func (t *ListTool) Name() string {
	return "reminder_list"
}

// Description 返回工具描述
func (t *ListTool) Description() string {
	return "列出用户的健康提醒，包括待完成、已发送和已完成的提醒。"
}

// Schema 返回工具参数模式
func (t *ListTool) Schema() core.ToolSchema {
	return core.ToolSchema{
		Type:        "object",
		Description: "列出健康提醒",
		Properties: map[string]core.Property{
			"status": {
				Type:        "string",
				Description: "提醒状态筛选：pending(待完成), sent(已发送), completed(已完成), 为空则返回全部",
			},
			"limit": {
				Type:        "integer",
				Description: "返回数量限制，默认 10",
			},
		},
		Required: []string{},
	}
}

// Execute 执行工具
func (t *ListTool) Execute(ctx context.Context, args map[string]any) (core.ToolResult, error) {
	status := tools.OptionalString(args, "status", "")
	limit := 10
	if val, ok := args["limit"].(float64); ok {
		limit = int(val)
	}

	query := t.db.WithContext(ctx).Order("scheduled_at ASC").Limit(limit)
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var reminders []model.Reminder
	if err := query.Find(&reminders).Error; err != nil {
		return tools.ErrorResult(err), nil
	}

	result := make([]map[string]any, 0, len(reminders))
	pendingCount := 0
	sentCount := 0
	completedCount := 0

	for _, r := range reminders {
		item := map[string]any{
			"id":          r.ID,
			"type":        r.ReminderType,
			"title":       r.Title,
			"description": r.Description,
			"status":      r.Status,
			"scheduled_at": r.ScheduledAt,
		}
		result = append(result, item)

		switch r.Status {
		case "pending":
			pendingCount++
		case "sent":
			sentCount++
		case "completed":
			completedCount++
		}
	}

	summary := fmt.Sprintf("找到 %d 个提醒，其中 %d 个待完成", len(result), pendingCount)
	if len(result) == 0 {
		summary = "暂无提醒"
	}

	return tools.SuccessResult(
		map[string]any{
			"count":           len(result),
			"pending_count":   pendingCount,
			"sent_count":      sentCount,
			"completed_count": completedCount,
			"reminders":       result,
			"has_pending":     pendingCount > 0,
		},
		summary,
	), nil
}

// CreateTool 创建提醒工具
type CreateTool struct {
	db *gorm.DB
}

// NewCreateTool 创建提醒创建工具
func NewCreateTool(db *gorm.DB) *CreateTool {
	return &CreateTool{db: db}
}

// Name 返回工具名称
func (t *CreateTool) Name() string {
	return "reminder_create"
}

// Description 返回工具描述
func (t *CreateTool) Description() string {
	return "创建新的健康提醒，支持一次性提醒和定期提醒。"
}

// Schema 返回工具参数模式
func (t *CreateTool) Schema() core.ToolSchema {
	return core.ToolSchema{
		Type:        "object",
		Description: "创建健康提醒",
		Properties: map[string]core.Property{
			"title": {
				Type:        "string",
				Description: "提醒标题",
			},
			"description": {
				Type:        "string",
				Description: "提醒描述",
			},
			"reminder_type": {
				Type:        "string",
				Description: "提醒类型：check_reminder(检查提醒), medication_reminder(用药提醒), custom(自定义)",
			},
			"scheduled_at": {
				Type:        "string",
				Description: "计划时间，ISO8601 格式",
			},
			"frequency": {
				Type:        "string",
				Description: "频率：once(一次性), daily(每天), weekly(每周), monthly(每月)",
			},
		},
		Required: []string{"title"},
	}
}

// Execute 执行工具
func (t *CreateTool) Execute(ctx context.Context, args map[string]any) (core.ToolResult, error) {
	title, err := tools.RequiredString(args, "title")
	if err != nil {
		return tools.ErrorResult(err), nil
	}

	description := tools.OptionalString(args, "description", "")
	reminderType := tools.OptionalString(args, "reminder_type", "custom")
	frequency := tools.OptionalString(args, "frequency", "once")

	// 解析计划时间
	scheduledAt := time.Now().AddDate(0, 0, 1) // 默认明天
	if atStr := tools.OptionalString(args, "scheduled_at", ""); atStr != "" {
		if parsed, err := time.Parse(time.RFC3339, atStr); err == nil {
			scheduledAt = parsed
		}
	}

	// 创建提醒
	reminder := model.Reminder{
		ReminderType: reminderType,
		Title:        title,
		Description:  description,
		ScheduledAt:  scheduledAt,
		Frequency:    frequency,
		Status:       "pending",
	}

	if err := t.db.WithContext(ctx).Create(&reminder).Error; err != nil {
		return tools.ErrorResult(err), nil
	}

	summary := fmt.Sprintf("已创建提醒：%s，计划时间 %s", title, scheduledAt.Format("YYYY-MM-DD HH:mm"))

	return tools.SuccessResult(
		map[string]any{
			"id":           reminder.ID,
			"title":        title,
			"type":         reminderType,
			"scheduled_at": scheduledAt.Format(time.RFC3339),
			"frequency":    frequency,
		},
		summary,
	), nil
}

// CompleteTool 完成提醒工具
type CompleteTool struct {
	db *gorm.DB
}

// NewCompleteTool 创建完成提醒工具
func NewCompleteTool(db *gorm.DB) *CompleteTool {
	return &CompleteTool{db: db}
}

// Name 返回工具名称
func (t *CompleteTool) Name() string {
	return "reminder_complete"
}

// Description 返回工具描述
func (t *CompleteTool) Description() string {
	return "标记提醒为已完成状态。"
}

// Schema 返回工具参数模式
func (t *CompleteTool) Schema() core.ToolSchema {
	return core.ToolSchema{
		Type:        "object",
		Description: "完成提醒",
		Properties: map[string]core.Property{
			"reminder_id": {
				Type:        "string",
				Description: "提醒ID",
			},
		},
		Required: []string{"reminder_id"},
	}
}

// Execute 执行工具
func (t *CompleteTool) Execute(ctx context.Context, args map[string]any) (core.ToolResult, error) {
	reminderID, err := tools.RequiredString(args, "reminder_id")
	if err != nil {
		return tools.ErrorResult(err), nil
	}

	now := time.Now()
	if err := t.db.WithContext(ctx).
		Model(&model.Reminder{}).
		Where("id = ?", reminderID).
		Updates(map[string]any{
			"status":       "completed",
			"completed_at": now,
		}).Error; err != nil {
		return tools.ErrorResult(err), nil
	}

	return tools.SuccessResult(
		map[string]any{
			"id":            reminderID,
			"status":        "completed",
			"completed_at":  now.Format(time.RFC3339),
		},
		"已标记提醒为完成",
	), nil
}
