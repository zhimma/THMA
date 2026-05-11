package riskengine

type RiskLevel string

const (
	RiskLevelNone    RiskLevel = "none"
	RiskLevelLow     RiskLevel = "low"
	RiskLevelMedium  RiskLevel = "medium"
	RiskLevelHigh    RiskLevel = "high"
	RiskLevelCritical RiskLevel = "critical"
)

type RiskCategory string

const (
	RiskCategoryMetric    RiskCategory = "metric"
	RiskCategoryLifestyle RiskCategory = "lifestyle"
	RiskCategoryMedication RiskCategory = "medication"
)

type Rule struct {
	Code         string     `json:"code"`
	Name         string     `json:"name"`
	Category     RiskCategory `json:"category"`
	MetricCode   string     `json:"metric_code"`
	ThresholdLow *float64   `json:"threshold_low"`
	ThresholdHigh *float64  `json:"threshold_high"`
	Severity     RiskLevel  `json:"severity"`
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	Suggestion   string     `json:"suggestion"`
}

type MetricInput struct {
	MetricCode string  `json:"metric_code"`
	MetricName string  `json:"metric_name"`
	Value      float64 `json:"value"`
	Unit       string  `json:"unit"`
	MeasuredAt string  `json:"measured_at"`
}

type Alert struct {
	RuleCode    string     `json:"rule_code"`
	RiskType    string     `json:"risk_type"`
	Severity    RiskLevel  `json:"severity"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Suggestion  string     `json:"suggestion"`
	TriggeredBy MetricInput `json:"triggered_by"`
}

type EvaluationResult struct {
	HasRisk  bool    `json:"has_risk"`
	Alerts   []Alert `json:"alerts"`
	Summary  string  `json:"summary"`
}