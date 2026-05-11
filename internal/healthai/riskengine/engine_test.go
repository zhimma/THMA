package riskengine

import (
	"testing"
)

func TestEngine_Evaluate_NoRisk(t *testing.T) {
	engine := NewEngine()
	metrics := []MetricInput{
		{MetricCode: "uric_acid", MetricName: "尿酸", Value: 350, Unit: "μmol/L", MeasuredAt: "2026-05-11"},
		{MetricCode: "fasting_glucose", MetricName: "空腹血糖", Value: 5.5, Unit: "mmol/L", MeasuredAt: "2026-05-11"},
		{MetricCode: "blood_pressure", MetricName: "血压", Value: 120, Unit: "mmHg", MeasuredAt: "2026-05-11"},
	}

	result := engine.Evaluate(metrics)

	if result.HasRisk {
		t.Errorf("expected no risk, got hasRisk=true")
	}
	if len(result.Alerts) != 0 {
		t.Errorf("expected 0 alerts, got %d", len(result.Alerts))
	}
	if result.Summary != "当前检测的指标均在正常范围内，未发现风险预警。" {
		t.Errorf("unexpected summary: %s", result.Summary)
	}
}

func TestEngine_Evaluate_UricAcidHigh(t *testing.T) {
	engine := NewEngine()
	metrics := []MetricInput{
		{MetricCode: "uric_acid", MetricName: "尿酸", Value: 450, Unit: "μmol/L", MeasuredAt: "2026-05-11"},
	}

	result := engine.Evaluate(metrics)

	if !result.HasRisk {
		t.Errorf("expected hasRisk=true, got false")
	}
	if len(result.Alerts) != 1 {
		t.Errorf("expected 1 alert, got %d", len(result.Alerts))
	}
	alert := result.Alerts[0]
	if alert.RuleCode != "uric_acid_high" {
		t.Errorf("expected rule code uric_acid_high, got %s", alert.RuleCode)
	}
	if alert.Severity != RiskLevelMedium {
		t.Errorf("expected severity medium, got %s", alert.Severity)
	}
	if alert.TriggeredBy.Value != 450 {
		t.Errorf("expected triggered value 450, got %f", alert.TriggeredBy.Value)
	}
}

func TestEngine_Evaluate_MultipleRisks(t *testing.T) {
	engine := NewEngine()
	metrics := []MetricInput{
		{MetricCode: "uric_acid", MetricName: "尿酸", Value: 550, Unit: "μmol/L", MeasuredAt: "2026-05-11"},
		{MetricCode: "fasting_glucose", MetricName: "空腹血糖", Value: 8.5, Unit: "mmol/L", MeasuredAt: "2026-05-11"},
	}

	result := engine.Evaluate(metrics)

	if !result.HasRisk {
		t.Errorf("expected hasRisk=true")
	}
	if len(result.Alerts) != 3 {
		t.Errorf("expected 3 alerts (uric_acid_high + uric_acid_very_high + fasting_glucose_high), got %d", len(result.Alerts))
	}
}

func TestEngine_GetRules(t *testing.T) {
	engine := NewEngine()
	rules := engine.GetRules()

	if len(rules) == 0 {
		t.Errorf("expected at least 1 rule")
	}
}

func TestEngine_GetRuleByCode(t *testing.T) {
	engine := NewEngine()
	rule := engine.GetRuleByCode("uric_acid_high")

	if rule == nil {
		t.Errorf("expected rule found")
	}
	if rule.Name != "尿酸偏高" {
		t.Errorf("expected name 尿酸偏高, got %s", rule.Name)
	}
}