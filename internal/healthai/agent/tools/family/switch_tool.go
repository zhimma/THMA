package family

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/zhimma/grove/internal/healthai/agent/core"
	"github.com/zhimma/grove/internal/healthai/agent/tools"
	"github.com/zhimma/grove/internal/model"
)

// SwitchTool 切换家庭成员工具
type SwitchTool struct {
	db *gorm.DB
}

// NewSwitchTool 创建切换工具
func NewSwitchTool(db *gorm.DB) *SwitchTool {
	return &SwitchTool{db: db}
}

// Name 返回工具名称
func (t *SwitchTool) Name() string {
	return "family_switch"
}

// Description 返回工具描述
func (t *SwitchTool) Description() string {
	return "切换当前关注家庭成员，支持通过姓名、关系（如爸爸、妈妈）匹配。"
}

// Schema 返回工具参数模式
func (t *SwitchTool) Schema() core.ToolSchema {
	return core.ToolSchema{
		Type:        "object",
		Description: "切换家庭成员",
		Properties: map[string]core.Property{
			"member_name": {
				Type:        "string",
				Description: "家庭成员姓名或关系，如 爸爸、妈妈、张三",
			},
			"member_id": {
				Type:        "string",
				Description: "家庭成员ID（如果已知）",
			},
		},
		Required: []string{},
	}
}

// Execute 执行工具
func (t *SwitchTool) Execute(ctx context.Context, args map[string]any) (core.ToolResult, error) {
	// 获取参数
	memberName := tools.OptionalString(args, "member_name", "")
	memberID := tools.OptionalString(args, "member_id", "")

	// 如果提供了 ID，直接查询
	if memberID != "" {
		var member model.FamilyMember
		if err := t.db.WithContext(ctx).Where("id = ?", memberID).First(&member).Error; err != nil {
			return tools.SuccessResult(
				map[string]any{
					"success": false,
					"error":   "未找到指定的家庭成员",
				},
				"未找到指定的家庭成员",
			), nil
		}

		return tools.SuccessResult(
			map[string]any{
				"success":          true,
				"family_member_id": member.ID,
				"name":             member.Name,
				"relationship":     member.Relationship,
			},
			fmt.Sprintf("已切换到 %s (%s)", member.Name, member.Relationship),
		), nil
	}

	// 通过名称匹配
	if memberName == "" {
		return tools.SuccessResult(
			map[string]any{
				"success": false,
				"error":   "请提供家庭成员姓名或ID",
			},
			"请提供家庭成员姓名或ID",
		), nil
	}

	// 查询家庭成员
	var members []model.FamilyMember
	if err := t.db.WithContext(ctx).
		Where("LOWER(name) = LOWER(?) OR LOWER(relationship) = LOWER(?)",
			memberName, memberName).
		Find(&members).Error; err != nil {
		return tools.ErrorResult(err), nil
	}

	if len(members) == 0 {
		// 列出所有家庭成员
		var allMembers []model.FamilyMember
		t.db.WithContext(ctx).Order("created_at ASC").Find(&allMembers)

		memberList := make([]map[string]any, 0, len(allMembers))
		for _, m := range allMembers {
			memberList = append(memberList, map[string]any{
				"id":           m.ID,
				"name":         m.Name,
				"relationship": m.Relationship,
			})
		}

		return tools.SuccessResult(
			map[string]any{
				"success":      false,
				"error":        fmt.Sprintf("未找到 '%s'，可用成员：", memberName),
				"members":      memberList,
				"member_count": len(allMembers),
			},
			fmt.Sprintf("未找到 '%s'，请从列表中选择", memberName),
		), nil
	}

	// 找到匹配的成员
	member := members[0]
	return tools.SuccessResult(
		map[string]any{
			"success":          true,
			"family_member_id": member.ID,
			"name":             member.Name,
			"relationship":     member.Relationship,
		},
		fmt.Sprintf("已切换到 %s (%s)", member.Name, member.Relationship),
	), nil
}

// ListTool 列出家庭成员工具
type ListTool struct {
	db *gorm.DB
}

// NewListTool 创建列表工具
func NewListTool(db *gorm.DB) *ListTool {
	return &ListTool{db: db}
}

// Name 返回工具名称
func (t *ListTool) Name() string {
	return "family_list"
}

// Description 返回工具描述
func (t *ListTool) Description() string {
	return "列出用户的所有家庭成员，包括姓名、关系等信息。"
}

// Schema 返回工具参数模式
func (t *ListTool) Schema() core.ToolSchema {
	return core.ToolSchema{
		Type:        "object",
		Description: "列出家庭成员",
		Properties:  map[string]core.Property{},
		Required:    []string{},
	}
}

// Execute 执行工具
func (t *ListTool) Execute(ctx context.Context, args map[string]any) (core.ToolResult, error) {
	var members []model.FamilyMember
	if err := t.db.WithContext(ctx).
		Order("is_default DESC, created_at ASC").
		Find(&members).Error; err != nil {
		return tools.ErrorResult(err), nil
	}

	result := make([]map[string]any, 0, len(members))
	for _, m := range members {
		result = append(result, map[string]any{
			"id":           m.ID,
			"name":         m.Name,
			"relationship": m.Relationship,
			"gender":       m.Gender,
			"is_default":   m.IsDefault,
		})
	}

	summary := fmt.Sprintf("找到 %d 个家庭成员", len(result))
	if len(result) == 0 {
		summary = "暂无家庭成员"
	}

	return tools.SuccessResult(
		map[string]any{
			"count":   len(result),
			"members": result,
		},
		summary,
	), nil
}
