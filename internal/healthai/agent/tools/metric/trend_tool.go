package metric

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/zhimma/grove/internal/healthai/agent/core"
	"github.com/zhimma/grove/internal/healthai/agent/tools"
	"github.com/zhimma/grove/internal/model"
)

// TrendTool 查询指标趋势工具
type TrendTool struct {
	db *gorm.DB
}

// NewTrendTool 创建指标趋势工具
func NewTrendTool(db *gorm.DB) *TrendTool {
	return &TrendTool{db: db}
}

// Name 返回工具名称
func (t *TrendTool) Name() string {
	return "metric_trend"
}

// Description 返回工具描述
func (t *TrendTool) Description() string {
	return "查询指定健康指标的历史趋势，如血压、血糖、体重、尿酸等。支持按时间范围筛选。"
}

// Schema 返回工具参数模式
func (t *TrendTool) Schema() core.ToolSchema {
	return core.ToolSchema{
		Type:        "object",
		Description: "查询健康指标趋势",
		Properties: map[string]core.Property{
			"metric_code": {
				Type:        "string",
				Description: "指标代码，如 blood_pressure, glucose, weight, uric_acid 等",
			},
			"time_range": {
				Type:        "string",
				Description: "时间范围，如 7d(7天), 30d(30天), 3m(3个月), 1y(1年)",
			},
			"family_member_id": {
				Type:        "string",
				Description: "家庭成员ID，为空则查询当前用户",
			},
		},
		Required: []string{"metric_code"},
	}
}

// Execute 执行工具
func (t *TrendTool) Execute(ctx context.Context, args map[string]any) (core.ToolResult, error) {
	// 获取参数
	metricCode, err := tools.RequiredString(args, "metric_code")
	if err != nil {
		return tools.ErrorResult(err), nil
	}

	timeRange := tools.OptionalString(args, "time_range", "30d")
	familyMemberID := tools.OptionalString(args, "family_member_id", "")

	// 计算时间范围
	since := calculateTimeRange(timeRange)

	// 查询数据库
	var records []model.HealthMetricRecord
	query := t.db.WithContext(ctx).
		Where("metric_code = ? AND measured_at >= ?", metricCode, since).
		Order("measured_at ASC")

	if familyMemberID != "" {
		query = query.Where("family_member_id = ?", familyMemberID)
	}

	if err := query.Find(&records).Error; err != nil {
		return tools.ErrorResult(err), nil
	}

	if len(records) == 0 {
		return tools.SuccessResult(
			map[string]any{
				"metric_code":  metricCode,
				"points":       []any{},
				"count":        0,
				"has_data":     false,
				"time_range":   timeRange,
			},
			fmt.Sprintf("未找到 %s 在 %s 内的数据记录", metricCode, timeRange),
		), nil
	}

	// 格式化结果
	points := make([]map[string]any, 0, len(records))
	for _, record := range records {
		point := map[string]any{
			"id":           record.ID,
			"metric_code":  record.MetricCode,
			"metric_name":  record.MetricName,
			"value":        record.Value,
			"unit":         record.Unit,
			"status":       record.Status,
			"measured_at":  record.MeasuredAt.Format(time.RFC3339),
		}

		// 添加参考范围
		if record.ReferenceLow != nil {
			point["reference_low"] = *record.ReferenceLow
		}
		if record.ReferenceHigh != nil {
			point["reference_high"] = *record.ReferenceHigh
		}

		points = append(points, point)
	}

	// 生成摘要
	latest := points[len(points)-1]
	summary := fmt.Sprintf("找到 %d 条 %s 记录，最新值 %.2f %s (%s)",
		len(points),
		latest["metric_name"],
		latest["value"],
		latest["unit"],
		latest["measured_at"],
	)

	return tools.SuccessResult(
		map[string]any{
			"metric_code": metricCode,
			"metric_name": latest["metric_name"],
			"points":      points,
			"count":       len(points),
			"has_data":    true,
			"latest":      latest,
			"time_range":  timeRange,
		},
		summary,
	), nil
}

// calculateTimeRange 计算时间范围
func calculateTimeRange(rangeStr string) time.Time {
	now := time.Now()
	switch rangeStr {
	case "7d":
		return now.AddDate(0, 0, -7)
	case "30d":
		return now.AddDate(0, 0, -30)
	case "90d", "3m":
		return now.AddDate(0, -3, 0)
	case "180d", "6m":
		return now.AddDate(0, -6, 0)
	case "1y":
		return now.AddDate(-1, 0, 0)
	default:
		return now.AddDate(0, 0, -30)
	}
}
