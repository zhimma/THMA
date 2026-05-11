package flows

// ReportAnalysisFlow 报告解析流程
// 用于解析用户上传的健康报告（检验报告、体检报告等）
var ReportAnalysisFlow = &Flow{
	Code:        "report_analysis_v1",
	Type:        FlowReportAnalysis,
	Version:     "1.0.0",
	Description: "解析健康报告，提取指标并生成归档草稿",
	Steps: []FlowStep{
		{
			Name:      "extract_text",
			ToolName:  "document_ocr",
			DependsOn: []string{},
			Async:     true,
			OutputKey: "ocr_result",
			RetryPolicy: RetryPolicy{
				MaxRetries:  2,
				RetryDelay:  5,
				BackoffType: "fixed",
			},
		},
		{
			Name:      "parse_metrics",
			ToolName:  "llm_extract_metrics",
			DependsOn: []string{"extract_text"},
			Async:     false,
			InputMap: map[string]string{
				"text": "ocr_result.text",
			},
			OutputKey: "parsed_metrics",
		},
		{
			Name:      "validate_metrics",
			ToolName:  "metric_validator",
			DependsOn: []string{"parse_metrics"},
			Async:     false,
			InputMap: map[string]string{
				"metrics": "parsed_metrics.metrics",
			},
			OutputKey: "validated_metrics",
		},
		{
			Name:      "create_archive_drafts",
			ToolName:  "archive_draft_create",
			DependsOn: []string{"validate_metrics"},
			Async:     false,
			InputMap: map[string]string{
				"metrics": "validated_metrics.items",
				"source":  "input.material_id",
			},
			OutputKey: "archive_drafts",
		},
		{
			Name:      "evaluate_risks",
			ToolName:  "risk_evaluate",
			DependsOn: []string{"validate_metrics"},
			Async:     true,
			Condition: StepCondition{
				Expression: "validated_metrics.has_abnormal == true",
			},
			InputMap: map[string]string{
				"metrics": "validated_metrics.items",
			},
			OutputKey: "risk_alerts",
		},
		{
			Name:      "generate_summary",
			ToolName:  "llm_generate_summary",
			DependsOn: []string{"create_archive_drafts"},
			Async:     false,
			InputMap: map[string]string{
				"drafts": "archive_drafts.items",
				"risks":  "risk_alerts.items",
			},
			OutputKey: "summary",
		},
	},
	ContextPolicy: ContextPolicy{
		UseStructuredFacts: true,
		UseHealthMemory:    true,
		UsePersonalRAG:     false,
		UsePublicKnowledge: true,
		RecentMessageLimit: 0,
	},
	Enabled: true,
}

// HealthInputFlow 健康记录流程
// 用于处理用户自然语言输入的健康数据
var HealthInputFlow = &Flow{
	Code:        "health_input_v1",
	Type:        FlowHealthInput,
	Version:     "1.0.0",
	Description: "从自然语言中提取健康指标并生成归档草稿",
	Steps: []FlowStep{
		{
			Name:      "extract_signals",
			ToolName:  "llm_extract_signals",
			DependsOn: []string{},
			Async:     false,
			InputMap: map[string]string{
				"text": "input.text",
			},
			OutputKey: "extracted_signals",
		},
		{
			Name:      "validate_signals",
			ToolName:  "signal_validator",
			DependsOn: []string{"extract_signals"},
			Async:     false,
			InputMap: map[string]string{
				"signals": "extracted_signals.items",
			},
			OutputKey: "validated_signals",
		},
		{
			Name:      "create_drafts",
			ToolName:  "archive_draft_create",
			DependsOn: []string{"validate_signals"},
			Async:     false,
			InputMap: map[string]string{
				"signals": "validated_signals.items",
				"source":  "input.conversation_id",
			},
			OutputKey: "archive_drafts",
		},
		{
			Name:      "generate_reply",
			ToolName:  "llm_generate_reply",
			DependsOn: []string{"create_drafts"},
			Async:     false,
			InputMap: map[string]string{
				"drafts": "archive_drafts.items",
			},
			OutputKey: "reply",
		},
	},
	ContextPolicy: ContextPolicy{
		UseStructuredFacts: true,
		UseHealthMemory:    true,
		UsePersonalRAG:     false,
		UsePublicKnowledge: false,
		RecentMessageLimit: 3,
	},
	Enabled: true,
}

// RAGQuestionFlow RAG问答流程
// 用于回答用户健康相关问题
var RAGQuestionFlow = &Flow{
	Code:        "rag_question_v1",
	Type:        FlowRAGQuestion,
	Version:     "1.0.0",
	Description: "使用RAG回答健康相关问题",
	Steps: []FlowStep{
		{
			Name:      "retrieve_knowledge",
			ToolName:  "rag_retrieve",
			DependsOn: []string{},
			Async:     false,
			InputMap: map[string]string{
				"query": "input.question",
			},
			OutputKey: "knowledge_chunks",
		},
		{
			Name:      "retrieve_health_facts",
			ToolName:  "health_fact_retrieve",
			DependsOn: []string{},
			Async:     false,
			InputMap: map[string]string{
				"query": "input.question",
			},
			OutputKey: "health_facts",
		},
		{
			Name:      "retrieve_memory",
			ToolName:  "memory_retrieve",
			DependsOn: []string{},
			Async:     false,
			InputMap: map[string]string{
				"query": "input.question",
			},
			OutputKey: "memories",
		},
		{
			Name:      "generate_answer",
			ToolName:  "llm_generate_answer",
			DependsOn: []string{"retrieve_knowledge", "retrieve_health_facts", "retrieve_memory"},
			Async:     false,
			InputMap: map[string]string{
				"question":  "input.question",
				"knowledge": "knowledge_chunks.items",
				"facts":     "health_facts.items",
				"memories":  "memories.items",
			},
			OutputKey: "answer",
		},
	},
	ContextPolicy: ContextPolicy{
		UseStructuredFacts: true,
		UseHealthMemory:    true,
		UsePersonalRAG:     true,
		UsePublicKnowledge: true,
		RecentMessageLimit: 5,
	},
	Enabled: true,
}

// RiskExplanationFlow 风险解释流程
// 用于为风险警报生成解释和建议
var RiskExplanationFlow = &Flow{
	Code:        "risk_explanation_v1",
	Type:        FlowRiskExplanation,
	Version:     "1.0.0",
	Description: "为健康风险生成解释和建议",
	Steps: []FlowStep{
		{
			Name:      "analyze_risk_context",
			ToolName:  "risk_context_analyzer",
			DependsOn: []string{},
			Async:     false,
			InputMap: map[string]string{
				"risk_id": "input.risk_id",
			},
			OutputKey: "risk_context",
		},
		{
			Name:      "generate_explanation",
			ToolName:  "llm_generate_risk_explanation",
			DependsOn: []string{"analyze_risk_context"},
			Async:     false,
			InputMap: map[string]string{
				"risk":    "risk_context.risk",
				"history": "risk_context.history",
			},
			OutputKey: "explanation",
		},
		{
			Name:      "suggest_actions",
			ToolName:  "llm_suggest_risk_actions",
			DependsOn: []string{"generate_explanation"},
			Async:     false,
			InputMap: map[string]string{
				"explanation": "explanation.text",
				"risk":        "risk_context.risk",
			},
			OutputKey: "suggested_actions",
		},
	},
	ContextPolicy: ContextPolicy{
		UseStructuredFacts: true,
		UseHealthMemory:    true,
		UsePersonalRAG:     false,
		UsePublicKnowledge: true,
		RecentMessageLimit: 0,
	},
	Enabled: true,
}

// MemoryExtractionFlow 记忆提取流程
// 用于从对话中提取健康记忆
var MemoryExtractionFlow = &Flow{
	Code:        "memory_extraction_v1",
	Type:        FlowMemoryExtraction,
	Version:     "1.0.0",
	Description: "从对话中提取健康记忆候选",
	Steps: []FlowStep{
		{
			Name:      "extract_memory_candidates",
			ToolName:  "llm_extract_memory",
			DependsOn: []string{},
			Async:     false,
			InputMap: map[string]string{
				"conversation": "input.messages",
			},
			OutputKey: "candidates",
		},
		{
			Name:      "validate_candidates",
			ToolName:  "memory_validator",
			DependsOn: []string{"extract_memory_candidates"},
			Async:     false,
			InputMap: map[string]string{
				"candidates": "candidates.items",
			},
			OutputKey: "validated_candidates",
		},
		{
			Name:      "check_duplicates",
			ToolName:  "memory_duplicate_checker",
			DependsOn: []string{"validate_candidates"},
			Async:     false,
			InputMap: map[string]string{
				"candidates": "validated_candidates.items",
			},
			OutputKey: "final_candidates",
		},
	},
	ContextPolicy: ContextPolicy{
		UseStructuredFacts: false,
		UseHealthMemory:    true,
		UsePersonalRAG:     false,
		UsePublicKnowledge: false,
		RecentMessageLimit: 10,
	},
	Enabled: true,
}

// PeriodicReportFlow 周期报告流程
// 用于生成周/月健康报告
var PeriodicReportFlow = &Flow{
	Code:        "periodic_report_v1",
	Type:        FlowPeriodicReport,
	Version:     "1.0.0",
	Description: "生成周期健康报告",
	Steps: []FlowStep{
		{
			Name:      "collect_period_data",
			ToolName:  "period_data_collector",
			DependsOn: []string{},
			Async:     false,
			InputMap: map[string]string{
				"period_start": "input.period_start",
				"period_end":   "input.period_end",
			},
			OutputKey: "period_data",
		},
		{
			Name:      "analyze_trends",
			ToolName:  "trend_analyzer",
			DependsOn: []string{"collect_period_data"},
			Async:     false,
			InputMap: map[string]string{
				"metrics": "period_data.metrics",
			},
			OutputKey: "trends",
		},
		{
			Name:      "collect_risks",
			ToolName:  "risk_collector",
			DependsOn: []string{},
			Async:     false,
			InputMap: map[string]string{
				"period_start": "input.period_start",
				"period_end":   "input.period_end",
			},
			OutputKey: "risks",
		},
		{
			Name:      "retrieve_memories",
			ToolName:  "memory_retrieve_period",
			DependsOn: []string{},
			Async:     false,
			InputMap: map[string]string{
				"period_start": "input.period_start",
				"period_end":   "input.period_end",
			},
			OutputKey: "memories",
		},
		{
			Name:      "generate_report",
			ToolName:  "llm_generate_periodic_report",
			DependsOn: []string{"analyze_trends", "collect_risks", "retrieve_memories"},
			Async:     false,
			InputMap: map[string]string{
				"data":     "period_data.summary",
				"trends":   "trends.analysis",
				"risks":    "risks.items",
				"memories": "memories.items",
			},
			OutputKey: "report",
		},
		{
			Name:      "create_memory_candidates",
			ToolName:  "memory_create_from_report",
			DependsOn: []string{"generate_report"},
			Async:     false,
			InputMap: map[string]string{
				"report": "report.content",
			},
			OutputKey: "memory_candidates",
		},
	},
	ContextPolicy: ContextPolicy{
		UseStructuredFacts: true,
		UseHealthMemory:    true,
		UsePersonalRAG:     false,
		UsePublicKnowledge: true,
		RecentMessageLimit: 0,
	},
	Enabled: true,
}

// FlowRegistry 流程注册表实现
type flowRegistry struct {
	flows map[FlowType]*Flow
}

// NewRegistry 创建新的流程注册表
func NewRegistry() Registry {
	return &flowRegistry{
		flows: make(map[FlowType]*Flow),
	}
}

// Register 注册流程
func (r *flowRegistry) Register(flow *Flow) {
	if r.flows == nil {
		r.flows = make(map[FlowType]*Flow)
	}
	r.flows[flow.Type] = flow
}

// Get 获取流程
func (r *flowRegistry) Get(flowType FlowType) (*Flow, bool) {
	flow, ok := r.flows[flowType]
	return flow, ok
}

// List 列出所有流程
func (r *flowRegistry) List() []*Flow {
	flows := make([]*Flow, 0, len(r.flows))
	for _, flow := range r.flows {
		flows = append(flows, flow)
	}
	return flows
}

// DefaultRegistry 默认流程注册表（内置所有标准流程）
func DefaultRegistry() Registry {
	registry := NewRegistry()
	registry.Register(ReportAnalysisFlow)
	registry.Register(HealthInputFlow)
	registry.Register(RAGQuestionFlow)
	registry.Register(RiskExplanationFlow)
	registry.Register(MemoryExtractionFlow)
	registry.Register(PeriodicReportFlow)
	return registry
}
