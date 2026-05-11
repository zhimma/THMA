package riskengine

import (
	"fmt"
	"strings"
)

type Engine struct {
	rules []Rule
}

func NewEngine() *Engine {
	return &Engine{rules: defaultRules()}
}

func NewEngineWithRules(rules []Rule) *Engine {
	return &Engine{rules: rules}
}

func defaultRules() []Rule {
	return []Rule{
		{
			Code:        "uric_acid_high",
			Name:        "尿酸偏高",
			Category:    RiskCategoryMetric,
			MetricCode:  "uric_acid",
			ThresholdHigh: floatPtr(420),
			Severity:    RiskLevelMedium,
			Title:       "尿酸偏高",
			Description: "尿酸值超过正常参考范围上限，可能提示代谢异常或痛风风险",
			Suggestion:  "建议减少高嘌呤食物摄入（如海鲜、动物内脏），多饮水，必要时咨询医生",
		},
		{
			Code:        "uric_acid_very_high",
			Name:        "尿酸显著偏高",
			Category:    RiskCategoryMetric,
			MetricCode:  "uric_acid",
			ThresholdHigh: floatPtr(540),
			Severity:    RiskLevelHigh,
			Title:       "尿酸显著偏高",
			Description: "尿酸值显著超过正常范围，痛风风险较高",
			Suggestion:  "建议尽快就医检查，遵医嘱进行降尿酸治疗",
		},
		{
			Code:        "fasting_glucose_high",
			Name:        "空腹血糖偏高",
			Category:    RiskCategoryMetric,
			MetricCode:  "fasting_glucose",
			ThresholdHigh: floatPtr(7.0),
			Severity:    RiskLevelMedium,
			Title:       "空腹血糖偏高",
			Description: "空腹血糖超过正常范围，可能提示糖尿病前期或糖尿病风险",
			Suggestion:  "建议控制碳水化合物摄入，增加运动，定期监测血糖",
		},
		{
			Code:        "fasting_glucose_very_high",
			Name:        "空腹血糖显著偏高",
			Category:    RiskCategoryMetric,
			MetricCode:  "fasting_glucose",
			ThresholdHigh: floatPtr(11.1),
			Severity:    RiskLevelHigh,
			Title:       "空腹血糖显著偏高",
			Description: "空腹血糖显著超标，糖尿病风险较高",
			Suggestion:  "建议尽快就医进行糖耐量检查，遵医嘱治疗",
		},
		{
			Code:        "blood_pressure_high",
			Name:        "血压偏高",
			Category:    RiskCategoryMetric,
			MetricCode:  "blood_pressure",
			ThresholdHigh: floatPtr(140),
			Severity:    RiskLevelMedium,
			Title:       "血压偏高",
			Description: "血压超过正常范围，可能提示高血压风险",
			Suggestion:  "建议减少盐摄入，控制体重，适当运动，定期监测血压",
		},
		{
			Code:        "blood_pressure_very_high",
			Name:        "血压显著偏高",
			Category:    RiskCategoryMetric,
			MetricCode:  "blood_pressure",
			ThresholdHigh: floatPtr(180),
			Severity:    RiskLevelCritical,
			Title:       "血压显著偏高",
			Description: "血压显著超标，高血压风险较高，需警惕心脑血管风险",
			Suggestion:  "建议立即就医检查，遵医嘱进行降压治疗",
		},
		{
			Code:        "weight_overweight",
			Name:        "体重超标",
			Category:    RiskCategoryMetric,
			MetricCode:  "weight",
			ThresholdHigh: floatPtr(90),
			Severity:    RiskLevelLow,
			Title:       "体重偏高",
			Description: "体重偏高可能增加代谢疾病风险",
			Suggestion:  "建议控制饮食，增加运动，逐步减重",
		},
	}
}

func (e *Engine) Evaluate(metrics []MetricInput) EvaluationResult {
	alerts := []Alert{}
	for _, metric := range metrics {
		for _, rule := range e.rules {
			if rule.MetricCode != metric.MetricCode {
				continue
			}
			if rule.ThresholdHigh != nil && metric.Value >= *rule.ThresholdHigh {
				alerts = append(alerts, Alert{
					RuleCode:    rule.Code,
					RiskType:    rule.Name,
					Severity:    rule.Severity,
					Title:       rule.Title,
					Description: rule.Description,
					Suggestion:  rule.Suggestion,
					TriggeredBy: metric,
				})
			}
		}
	}
	result := EvaluationResult{
		HasRisk: len(alerts) > 0,
		Alerts:  alerts,
	}
	if len(alerts) == 0 {
		result.Summary = "当前检测的指标均在正常范围内，未发现风险预警。"
	} else {
		result.Summary = buildSummary(alerts)
	}
	return result
}

func (e *Engine) GetRules() []Rule {
	return e.rules
}

func (e *Engine) GetRuleByCode(code string) *Rule {
	for _, rule := range e.rules {
		if rule.Code == code {
			return &rule
		}
	}
	return nil
}

func buildSummary(alerts []Alert) string {
	if len(alerts) == 0 {
		return ""
	}
	severityCount := make(map[RiskLevel]int)
	for _, alert := range alerts {
		severityCount[alert.Severity]++
	}
	var parts []string
	if severityCount[RiskLevelCritical] > 0 {
		parts = append(parts, fmt.Sprintf("%d项高风险预警", severityCount[RiskLevelCritical]))
	}
	if severityCount[RiskLevelHigh] > 0 {
		parts = append(parts, fmt.Sprintf("%d项较高风险", severityCount[RiskLevelHigh]))
	}
	if severityCount[RiskLevelMedium] > 0 {
		parts = append(parts, fmt.Sprintf("%d项中等风险", severityCount[RiskLevelMedium]))
	}
	if severityCount[RiskLevelLow] > 0 {
		parts = append(parts, fmt.Sprintf("%d项低风险提醒", severityCount[RiskLevelLow]))
	}
	return strings.Join(parts, "、") + "，建议关注并根据建议采取措施。"
}

func floatPtr(v float64) *float64 {
	return &v
}