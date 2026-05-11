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

// RecordTool 创建健康指标记录工具
type RecordTool struct {
	db *gorm.DB
}

// NewRecordTool 创建记录工具
func NewRecordTool(db *gorm.DB) *RecordTool {
	return &RecordTool{db: db}
}

// Name 返回工具名称
func (t *RecordTool) Name() string {
	return "health_metric_record"
}

// Description 返回工具描述
func (t *RecordTool) Description() string {
	return "记录新的健康指标数据，如血压、血糖、体重等。会自动生成待确认的归档草稿。"
}

// Schema 返回工具参数模式
func (t *RecordTool) Schema() core.ToolSchema {
	return core.ToolSchema{
		Type:        "object",
		Description: "记录健康指标",
		Properties: map[string]core.Property{
			"metric_code": {
				Type:        "string",
				Description: "指标代码，如 blood_pressure, glucose, weight, uric_acid, heart_rate",
			},
			"metric_name": {
				Type:        "string",
				Description: "指标显示名称",
			},
			"value": {
				Type:        "number",
				Description: "指标数值",
			},
			"unit": {
				Type:        "string",
				Description: "单位，如 mmHg, mg/dL, kg",
			},
			"measured_at": {
				Type:        "string",
				Description: "测量时间，ISO8601 格式，如 2024-01-15T10:30:00Z",
			},
			"systolic": {
				Type:        "number",
				Description: "收缩压（仅用于血压）",
			},
			"diastolic": {
				Type:        "number",
				Description: "舒张压（仅用于血压）",
			},
			"reference_low": {
				Type:        "number",
				Description: "参考范围下限",
			},
			"reference_high": {
				Type:        "number",
				Description: "参考范围上限",
			},
		},
		Required: []string{"metric_code", "metric_name", "value"},
	}
}

// Execute 执行工具
func (t *RecordTool) Execute(ctx context.Context, args map[string]any) (core.ToolResult, error) {
	// 获取必需参数
	metricCode, err := tools.RequiredString(args, "metric_code")
	if err != nil {
		return tools.ErrorResult(err), nil
	}

	metricName, err := tools.RequiredString(args, "metric_name")
	if err != nil {
		return tools.ErrorResult(err), nil
	}

	value, err := tools.RequiredFloat64(args, "value")
	if err != nil {
		return tools.ErrorResult(err), nil
	}

	// 获取可选参数
	unit := tools.OptionalString(args, "unit", getDefaultUnit(metricCode))
	measuredAtStr := tools.OptionalString(args, "measured_at", "")
	measuredAt := time.Now()
	if measuredAtStr != "" {
		parsed, err := time.Parse(time.RFC3339, measuredAtStr)
		if err == nil {
			measuredAt = parsed
		}
	}

	// 创建记录
	record := model.HealthMetricRecord{
		MetricCode: metricCode,
		MetricName: metricName,
		Value:      value,
		Unit:       unit,
		MeasuredAt: measuredAt,
	}

	// 处理特殊字段
	if metricCode == "blood_pressure" {
		systolic := tools.OptionalFloat64(args, "systolic", 0)
		_ = tools.OptionalFloat64(args, "diastolic", 0) // diastolic stored for future use
		if systolic > 0 {
			record.Value = systolic
		}
		// 参考范围
		refHigh := float64(140)
		record.ReferenceHigh = &refHigh
	} else {
		refLow := tools.OptionalFloat64(args, "reference_low", 0)
		refHigh := tools.OptionalFloat64(args, "reference_high", 0)
		if refLow > 0 {
			record.ReferenceLow = &refLow
		}
		if refHigh > 0 {
			record.ReferenceHigh = &refHigh
		}
	}

	// 确定状态
	record.Status = t.determineStatus(record)

	// 保存到数据库
	if err := t.db.WithContext(ctx).Create(&record).Error; err != nil {
		return tools.ErrorResult(err), nil
	}

	// 创建待确认归档草稿
	draft := model.ArchiveDraft{
		Status:    "pending",
		Title:     fmt.Sprintf("%s记录 - %s", metricName, measuredAt.Format("YYYY-MM-DD")),
		Category:  "manual_entry",
		DraftData: map[string]any{
			"records": []map[string]any{
				{
					"metric_code": metricCode,
					"metric_name": metricName,
					"value":       value,
					"unit":        unit,
					"measured_at": measuredAt.Format(time.RFC3339),
					"status":      record.Status,
				},
			},
		},
		EditedData: map[string]any{},
		Summary:    fmt.Sprintf("通过Agent记录的%s数据", metricName),
	}

	if err := t.db.WithContext(ctx).Create(&draft).Error; err != nil {
		// 如果创建草稿失败，记录错误但不中断流程
		fmt.Printf("创建归档草稿失败: %v\n", err)
	}

	// 生成摘要
	summary := fmt.Sprintf("已记录 %s: %.2f %s (%s)",
		metricName,
		value,
		unit,
		measuredAt.Format("YYYY-MM-DD"),
	)

	if record.Status == "abnormal" {
		summary += "，指标异常"
	} else if record.Status == "high" || record.Status == "low" {
		summary += "，指标超出正常范围"
	}

	resultData := map[string]any{
		"record_id":     record.ID,
		"metric_code":   metricCode,
		"metric_name":   metricName,
		"value":         value,
		"unit":          unit,
		"status":        record.Status,
		"measured_at":   measuredAt.Format(time.RFC3339),
		"created_draft": draft.ID != "",
	}

	if draft.ID != "" {
		resultData["draft_id"] = draft.ID
	}

	return tools.SuccessResult(resultData, summary), nil
}

// determineStatus 根据参考范围确定状态
func (t *RecordTool) determineStatus(record model.HealthMetricRecord) string {
	if record.ReferenceHigh != nil && record.Value > *record.ReferenceHigh {
		return "high"
	}
	if record.ReferenceLow != nil && record.Value < *record.ReferenceLow {
		return "low"
	}
	return "normal"
}

// getDefaultUnit 获取默认单位
func getDefaultUnit(metricCode string) string {
	switch metricCode {
	case "blood_pressure":
		return "mmHg"
	case "glucose", "fasting_glucose":
		return "mmol/L"
	case "weight":
		return "kg"
	case "uric_acid":
		return "μmol/L"
	case "heart_rate":
		return "bpm"
	default:
		return ""
	}
}
