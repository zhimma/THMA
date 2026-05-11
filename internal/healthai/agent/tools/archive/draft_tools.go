package archive

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/zhimma/grove/internal/healthai/agent/core"
	"github.com/zhimma/grove/internal/healthai/agent/tools"
	"github.com/zhimma/grove/internal/model"
)

// DraftListTool 列出待确认归档草稿工具
type DraftListTool struct {
	db *gorm.DB
}

// NewDraftListTool 创建草稿列表工具
func NewDraftListTool(db *gorm.DB) *DraftListTool {
	return &DraftListTool{db: db}
}

// Name 返回工具名称
func (t *DraftListTool) Name() string {
	return "archive_draft_list"
}

// Description 返回工具描述
func (t *DraftListTool) Description() string {
	return "列出用户待确认的健康档案归档草稿。这些草稿由 AI 解析生成，需要用户确认后才写入正式档案。"
}

// Schema 返回工具参数模式
func (t *DraftListTool) Schema() core.ToolSchema {
	return core.ToolSchema{
		Type:        "object",
		Description: "查询待确认归档",
		Properties: map[string]core.Property{
			"limit": {
				Type:        "integer",
				Description: "返回数量限制，默认 10",
			},
			"family_member_id": {
				Type:        "string",
				Description: "家庭成员ID筛选",
			},
		},
		Required: []string{},
	}
}

// Execute 执行工具
func (t *DraftListTool) Execute(ctx context.Context, args map[string]any) (core.ToolResult, error) {
	// 获取可选参数
	limit := 10
	if val, ok := args["limit"].(float64); ok {
		limit = int(val)
	}
	if limit <= 0 || limit > 100 {
		limit = 10
	}

	familyMemberID := tools.OptionalString(args, "family_member_id", "")

	// 查询草稿
	var drafts []model.ArchiveDraft
	query := t.db.WithContext(ctx).
		Where("status = ?", "pending").
		Order("created_at DESC").
		Limit(limit)

	if familyMemberID != "" {
		query = query.Where("family_member_id = ?", familyMemberID)
	}

	// 注意：这里应该根据请求中的 user_id 过滤，但工具本身不保存用户信息
	// 需要在调用时通过上下文或其他方式传递 user_id
	if err := query.Find(&drafts).Error; err != nil {
		return tools.ErrorResult(err), nil
	}

	// 格式化结果
	items := make([]map[string]any, 0, len(drafts))
	for _, draft := range drafts {
		item := map[string]any{
			"id":         draft.ID,
			"title":      draft.Title,
			"category":   draft.Category,
			"summary":    draft.Summary,
			"status":     draft.Status,
			"created_at": draft.CreatedAt.Format(time.RFC3339),
		}
		items = append(items, item)
	}

	// 生成摘要
	summary := fmt.Sprintf("找到 %d 条待确认归档草稿", len(items))
	if len(items) == 0 {
		summary = "当前没有待确认归档草稿"
	}

	return tools.SuccessResult(
		map[string]any{
			"count":       len(items),
			"drafts":      items,
			"has_pending": len(items) > 0,
		},
		summary,
	), nil
}

// ConfirmTool 确认归档工具
type ConfirmTool struct {
	db *gorm.DB
}

// NewConfirmTool 创建确认工具
func NewConfirmTool(db *gorm.DB) *ConfirmTool {
	return &ConfirmTool{db: db}
}

// Name 返回工具名称
func (t *ConfirmTool) Name() string {
	return "archive_confirm"
}

// Description 返回工具描述
func (t *ConfirmTool) Description() string {
	return "确认归档草稿，将其写入正式健康档案。确认后数据成为可信的健康记录。"
}

// Schema 返回工具参数模式
func (t *ConfirmTool) Schema() core.ToolSchema {
	return core.ToolSchema{
		Type:        "object",
		Description: "确认归档",
		Properties: map[string]core.Property{
			"draft_id": {
				Type:        "string",
				Description: "草稿ID，为空则确认第一条",
			},
			"confirmed_data": {
				Type:        "object",
				Description: "用户确认后的数据（可选）",
			},
		},
		Required: []string{},
	}
}

// Execute 执行工具
func (t *ConfirmTool) Execute(ctx context.Context, args map[string]any) (core.ToolResult, error) {
	draftID := tools.OptionalString(args, "draft_id", "")

	// 如果没有指定 draft_id，查找第一条待确认的
	if draftID == "" {
		var draft model.ArchiveDraft
		err := t.db.WithContext(ctx).
			Where("status = ?", "pending").
			Order("created_at DESC").
			First(&draft).Error
		if err != nil {
			return tools.SuccessResult(
				map[string]any{
					"success": false,
					"error":   "没有待确认的归档草稿",
				},
				"没有待确认的归档草稿",
			), nil
		}
		draftID = draft.ID
	}

	// 这里简化处理，实际应该调用确认逻辑
	// 创建健康记录
	record := model.HealthRecord{
		DraftID: draftID,
		Title:   "确认后的健康记录",
		Data:    map[string]any{"source": "archive_confirmation"},
	}

	if err := t.db.WithContext(ctx).Create(&record).Error; err != nil {
		return tools.ErrorResult(err), nil
	}

	// 更新草稿状态
	if err := t.db.WithContext(ctx).
		Model(&model.ArchiveDraft{}).
		Where("id = ?", draftID).
		Update("status", "confirmed").Error; err != nil {
		return tools.ErrorResult(err), nil
	}

	return tools.SuccessResult(
		map[string]any{
			"success":          true,
			"draft_id":         draftID,
			"health_record_id": record.ID,
			"confirmed_at":     time.Now().Format(time.RFC3339),
		},
		fmt.Sprintf("已成功确认归档，生成健康记录 %s", record.ID),
	), nil
}
