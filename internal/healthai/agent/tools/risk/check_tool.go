package risk

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/zhimma/grove/internal/healthai/agent/core"
	"github.com/zhimma/grove/internal/healthai/agent/tools"
	"github.com/zhimma/grove/internal/healthai/riskengine"
	"github.com/zhimma/grove/internal/model"
)

// CheckTool 风险检查工具
type CheckTool struct {
	db     *gorm.DB
	engine *riskengine.Engine
}

// NewCheckTool 创建风险检查工具
func NewCheckTool(db *gorm.DB) *CheckTool {
	return &CheckTool{
		db:     db,
		engine: riskengine.NewEngine(),
	}
}

// Name 返回工具名称
func (t *CheckTool) Name() string {
	return "risk_check"
}

// Description 返回工具描述
func (t *CheckTool) Description() string {
	return "检查用户当前的风险预警状态，基于最近的健康数据分析潜在健康风险。"
}

// Schema 返回工具参数模式
func (t *CheckTool) Schema() core.ToolSchema {
	return core.ToolSchema{
		Type:        "object",
		Description: "检查风险预警",
		Properties: map[string]core.Property{
			"family_member_id": {
				Type:        "string",
				Description: "家庭成员ID，为空则检查当前用户",
			},
			"include_history": {
				Type:        "boolean",
				Description: "是否包含历史已解决的风险",
			},
		},
		Required: []string{},
	}
}

// Execute 执行工具
func (t *CheckTool) Execute(ctx context.Context, args map[string]any) (core.ToolResult, error) {
	familyMemberID := tools.OptionalString(args, "family_member_id", "")
	includeHistory := tools.OptionalBool(args, "include_history", false)

	// 查询活跃风险预警
	var alerts []model.RiskAlert
	query := t.db.WithContext(ctx).
		Where("status = ?", "open").
		Order("triggered_at DESC")

	if familyMemberID != "" {
		query = query.Where("family_member_id = ?", familyMemberID)
	}

	if !includeHistory {
		query = query.Where("status = ?", "open")
	}

	if err := query.Limit(20).Find(&alerts).Error; err != nil {
		return tools.ErrorResult(err), nil
	}

	// 格式化结果
	resultAlerts := make([]map[string]any, 0, len(alerts))
	for _, alert := range alerts {
		item := map[string]any{
			"id":          alert.ID,
			"risk_type":   alert.RiskType,
			"severity":    alert.Severity,
			"title":       alert.Title,
			"description": alert.Description,
			"status":      alert.Status,
			"triggered_at": alert.TriggeredAt,
		}
		resultAlerts = append(resultAlerts, item)
	}

	// 统计风险等级
	highCount := 0
	mediumCount := 0
	lowCount := 0
	for _, alert := range alerts {
		switch alert.Severity {
		case "high", "critical":
			highCount++
		case "medium":
			mediumCount++
		case "low":
			lowCount++
		}
	}

	// 生成摘要
	summary := fmt.Sprintf("发现 %d 个风险预警", len(resultAlerts))
	if highCount > 0 {
		summary = fmt.Sprintf("发现 %d 个高风险预警，%d 个中等风险，%d 个低风险", highCount, mediumCount, lowCount)
	} else if len(resultAlerts) == 0 {
		summary = "当前没有发现风险预警"
	}

	return tools.SuccessResult(
		map[string]any{
			"count":        len(resultAlerts),
			"high_count":   highCount,
			"medium_count": mediumCount,
			"low_count":    lowCount,
			"alerts":       resultAlerts,
			"has_risk":     len(resultAlerts) > 0,
			"has_high_risk": highCount > 0,
		},
		summary,
	), nil
}

// ExplainTool 风险解释工具
type ExplainTool struct {
	db *gorm.DB
}

// NewExplainTool 创建风险解释工具
func NewExplainTool(db *gorm.DB) *ExplainTool {
	return &ExplainTool{db: db}
}

// Name 返回工具名称
func (t *ExplainTool) Name() string {
	return "risk_explain"
}

// Description 返回工具描述
func (t *ExplainTool) Description() string {
	return "解释特定风险预警的详细信息，包括原因、建议和注意事项。"
}

// Schema 返回工具参数模式
func (t *ExplainTool) Schema() core.ToolSchema {
	return core.ToolSchema{
		Type:        "object",
		Description: "解释风险详情",
		Properties: map[string]core.Property{
			"risk_id": {
				Type:        "string",
				Description: "风险预警ID",
			},
			"risk_type": {
				Type:        "string",
				Description: "风险类型代码",
			},
		},
		Required: []string{},
	}
}

// Execute 执行工具
func (t *ExplainTool) Execute(ctx context.Context, args map[string]any) (core.ToolResult, error) {
	riskID := tools.OptionalString(args, "risk_id", "")
	riskType := tools.OptionalString(args, "risk_type", "")

	if riskID == "" && riskType == "" {
		return tools.SuccessResult(
			map[string]any{
				"success": false,
				"error":   "请提供 risk_id 或 risk_type",
			},
			"请提供风险ID或风险类型",
		), nil
	}

	var alert model.RiskAlert
	query := t.db.WithContext(ctx)
	if riskID != "" {
		query = query.Where("id = ?", riskID)
	} else {
		query = query.Where("risk_type = ?", riskType).Order("triggered_at DESC")
	}

	if err := query.First(&alert).Error; err != nil {
		return tools.SuccessResult(
			map[string]any{
				"success": false,
				"error":   "未找到指定的风险预警",
			},
			"未找到指定的风险预警",
		), nil
	}

	return tools.SuccessResult(
		map[string]any{
			"id":          alert.ID,
			"risk_type":   alert.RiskType,
			"severity":    alert.Severity,
			"title":       alert.Title,
			"description": alert.Description,
			"explanation": fmt.Sprintf("%s: %s", alert.Title, alert.Description),
		},
		fmt.Sprintf("【%s】%s", alert.Title, alert.Description),
	), nil
}
