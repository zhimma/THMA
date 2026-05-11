package model

import (
	"time"

	"github.com/zhimma/grove/internal/datatype"
)

type AIPromptTemplate struct {
	Base
	Code        string           `gorm:"size:120;not null;index:idx_ai_prompt_templates_code_version,priority:1" json:"code"`
	Version     string           `gorm:"size:60;not null;index:idx_ai_prompt_templates_code_version,priority:2" json:"version"`
	Locale      string           `gorm:"size:20;not null;default:'zh-CN'" json:"locale"`
	TaskType    string           `gorm:"size:80;not null;index" json:"task_type"`
	Content     string           `gorm:"type:text;not null" json:"content"`
	InputSchema datatype.JSONMap `gorm:"type:jsonb;not null" json:"input_schema"`
	Metadata    datatype.JSONMap `gorm:"type:jsonb;not null" json:"metadata"`
	Status      string           `gorm:"size:30;not null;default:'draft';index" json:"status"`
}

func (AIPromptTemplate) TableName() string { return "ai_prompt_templates" }

type AISchemaContract struct {
	Base
	Code    string           `gorm:"size:120;not null;index:idx_ai_schema_contracts_code_version,priority:1" json:"code"`
	Version string           `gorm:"size:60;not null;index:idx_ai_schema_contracts_code_version,priority:2" json:"version"`
	Schema  datatype.JSONMap `gorm:"type:jsonb;not null" json:"schema"`
	Status  string           `gorm:"size:30;not null;default:'draft';index" json:"status"`
}

func (AISchemaContract) TableName() string { return "ai_schema_contracts" }

type AIFlowDefinition struct {
	Base
	Code          string             `gorm:"size:120;not null;uniqueIndex" json:"code"`
	FlowType      string             `gorm:"size:80;not null;index" json:"flow_type"`
	Version       string             `gorm:"size:60;not null" json:"version"`
	Engine        string             `gorm:"size:60;not null;default:'eino'" json:"engine"`
	PromptCodes   datatype.JSONSlice `gorm:"type:jsonb;not null" json:"prompt_codes"`
	SchemaCodes   datatype.JSONSlice `gorm:"type:jsonb;not null" json:"schema_codes"`
	ContextPolicy datatype.JSONMap   `gorm:"type:jsonb;not null" json:"context_policy"`
	Status        string             `gorm:"size:30;not null;default:'draft';index" json:"status"`
}

func (AIFlowDefinition) TableName() string { return "ai_flow_definitions" }

type AIFlowRun struct {
	Base
	TraceID         string           `gorm:"size:80;not null;uniqueIndex" json:"trace_id"`
	UserID          string           `gorm:"size:64;not null;index" json:"user_id"`
	FamilyMemberID  string           `gorm:"size:64;index" json:"family_member_id,omitempty"`
	FlowCode        string           `gorm:"size:120;not null;index" json:"flow_code"`
	FlowType        string           `gorm:"size:80;not null;index" json:"flow_type"`
	FlowVersion     string           `gorm:"size:60;not null" json:"flow_version"`
	Status          string           `gorm:"size:30;not null;index" json:"status"`
	InputSnapshot   datatype.JSONMap `gorm:"type:jsonb;not null" json:"input_snapshot"`
	ContextSnapshot datatype.JSONMap `gorm:"type:jsonb;not null" json:"context_snapshot"`
	OutputSnapshot  datatype.JSONMap `gorm:"type:jsonb;not null" json:"output_snapshot"`
	Error           string           `gorm:"type:text;not null;default:''" json:"error"`
	StartedAt       time.Time        `gorm:"not null" json:"started_at"`
	FinishedAt      *time.Time       `json:"finished_at,omitempty"`
}

func (AIFlowRun) TableName() string { return "ai_flow_runs" }

type ModelCallLog struct {
	Base
	TraceID          string           `gorm:"size:80;not null;index" json:"trace_id"`
	UserID           string           `gorm:"size:64;not null;index" json:"user_id"`
	FamilyMemberID   string           `gorm:"size:64;index" json:"family_member_id,omitempty"`
	TaskType         string           `gorm:"size:80;not null;index" json:"task_type"`
	Provider         string           `gorm:"size:60;not null" json:"provider"`
	Model            string           `gorm:"size:120;not null" json:"model"`
	PromptCode       string           `gorm:"size:120;not null;default:''" json:"prompt_code"`
	PromptVersion    string           `gorm:"size:60;not null;default:''" json:"prompt_version"`
	InputSnapshot    datatype.JSONMap `gorm:"type:jsonb;not null" json:"input_snapshot"`
	OutputSnapshot   datatype.JSONMap `gorm:"type:jsonb;not null" json:"output_snapshot"`
	PromptTokens     int              `gorm:"not null;default:0" json:"prompt_tokens"`
	CompletionTokens int              `gorm:"not null;default:0" json:"completion_tokens"`
	TotalTokens      int              `gorm:"not null;default:0" json:"total_tokens"`
	LatencyMS        int64            `gorm:"not null;default:0" json:"latency_ms"`
	Status           string           `gorm:"size:30;not null;index" json:"status"`
	Error            string           `gorm:"type:text;not null;default:''" json:"error"`
	StartedAt        time.Time        `gorm:"not null" json:"started_at"`
	FinishedAt       *time.Time       `json:"finished_at,omitempty"`
}

func (ModelCallLog) TableName() string { return "model_call_logs" }

type RAGCorpus struct {
	Base
	Code        string           `gorm:"size:120;not null;uniqueIndex" json:"code"`
	Name        string           `gorm:"size:200;not null" json:"name"`
	Scope       string           `gorm:"size:30;not null;index" json:"scope"`
	Description string           `gorm:"type:text;not null;default:''" json:"description"`
	Metadata    datatype.JSONMap `gorm:"type:jsonb;not null" json:"metadata"`
}

func (RAGCorpus) TableName() string { return "rag_corpora" }

type RAGDocument struct {
	Base
	CorpusID       string           `gorm:"size:64;not null;index" json:"corpus_id"`
	UserID         string           `gorm:"size:64;not null;default:'';index" json:"user_id"`
	FamilyMemberID string           `gorm:"size:64;not null;default:'';index" json:"family_member_id"`
	Title          string           `gorm:"size:240;not null" json:"title"`
	SourceType     string           `gorm:"size:60;not null" json:"source_type"`
	SourceID       string           `gorm:"size:64;not null;default:'';index" json:"source_id"`
	ContentHash    string           `gorm:"size:80;not null;default:'';index" json:"content_hash"`
	Metadata       datatype.JSONMap `gorm:"type:jsonb;not null" json:"metadata"`
}

func (RAGDocument) TableName() string { return "rag_documents" }

type RAGChunk struct {
	Base
	CorpusID       string           `gorm:"size:64;not null;index" json:"corpus_id"`
	DocumentID     string           `gorm:"size:64;not null;index" json:"document_id"`
	UserID         string           `gorm:"size:64;not null;default:'';index" json:"user_id"`
	FamilyMemberID string           `gorm:"size:64;not null;default:'';index" json:"family_member_id"`
	ChunkIndex     int              `gorm:"not null" json:"chunk_index"`
	Content        string           `gorm:"type:text;not null" json:"content"`
	EmbeddingModel string           `gorm:"size:120;not null;default:''" json:"embedding_model"`
	Metadata       datatype.JSONMap `gorm:"type:jsonb;not null" json:"metadata"`
}

func (RAGChunk) TableName() string { return "rag_chunks" }

type HealthMemoryItem struct {
	Base
	UserID         string           `gorm:"size:64;not null;index" json:"user_id"`
	FamilyMemberID string           `gorm:"size:64;index" json:"family_member_id,omitempty"`
	MemoryType     string           `gorm:"size:60;not null;index" json:"memory_type"`
	Content        string           `gorm:"type:text;not null" json:"content"`
	Evidence       datatype.JSONMap `gorm:"type:jsonb;not null" json:"evidence"`
	Confidence     float64          `gorm:"not null;default:0" json:"confidence"`
	SourceType     string           `gorm:"size:60;not null" json:"source_type"`
	SourceID       string           `gorm:"size:64;not null;default:'';index" json:"source_id"`
	Status         string           `gorm:"size:30;not null;default:'active';index" json:"status"`
	ValidFrom      time.Time        `gorm:"not null" json:"valid_from"`
	ValidTo        *time.Time       `json:"valid_to,omitempty"`
}

func (HealthMemoryItem) TableName() string { return "health_memory_items" }

type HealthMemoryCandidate struct {
	Base
	UserID         string           `gorm:"size:64;not null;index" json:"user_id"`
	FamilyMemberID string           `gorm:"size:64;index" json:"family_member_id,omitempty"`
	MemoryType     string           `gorm:"size:60;not null;index" json:"memory_type"`
	Content        string           `gorm:"type:text;not null" json:"content"`
	Evidence       datatype.JSONMap `gorm:"type:jsonb;not null" json:"evidence"`
	Confidence     float64          `gorm:"not null;default:0" json:"confidence"`
	SourceType     string           `gorm:"size:60;not null" json:"source_type"`
	SourceID       string           `gorm:"size:64;not null;default:'';index" json:"source_id"`
	Status         string           `gorm:"size:30;not null;default:'pending';index" json:"status"`
	ReviewedBy     string           `gorm:"size:64;not null;default:''" json:"reviewed_by"`
	ReviewedAt     *time.Time       `json:"reviewed_at,omitempty"`
}

func (HealthMemoryCandidate) TableName() string { return "health_memory_candidates" }

type AIEvaluationSample struct {
	Base
	TraceID          string           `gorm:"size:80;not null;index" json:"trace_id"`
	UserID           string           `gorm:"size:64;not null;index" json:"user_id"`
	TaskType         string           `gorm:"size:80;not null;index" json:"task_type"`
	InputSnapshot    datatype.JSONMap `gorm:"type:jsonb;not null" json:"input_snapshot"`
	OutputSnapshot   datatype.JSONMap `gorm:"type:jsonb;not null" json:"output_snapshot"`
	ExpectedSnapshot datatype.JSONMap `gorm:"type:jsonb;not null" json:"expected_snapshot"`
	ReviewStatus     string           `gorm:"size:30;not null;default:'pending';index" json:"review_status"`
	ReviewerID       string           `gorm:"size:64;not null;default:''" json:"reviewer_id"`
	ReviewedAt       *time.Time       `json:"reviewed_at,omitempty"`
}

func (AIEvaluationSample) TableName() string { return "ai_evaluation_samples" }

type AgentSession struct {
	Base
	UserID         string `gorm:"size:64;not null;index:idx_agent_sessions_user_status,priority:1" json:"user_id"`
	FamilyMemberID string `gorm:"size:64;index" json:"family_member_id,omitempty"`
	Title          string `gorm:"size:120;not null;default:''" json:"title"`
	Status         string `gorm:"size:30;not null;default:'active';index:idx_agent_sessions_user_status,priority:2" json:"status"`
}

func (AgentSession) TableName() string { return "agent_sessions" }

type AgentMessage struct {
	Base
	SessionID   string           `gorm:"size:64;not null;index:idx_agent_messages_session_time,priority:1" json:"session_id"`
	UserID      string           `gorm:"size:64;not null;index" json:"user_id"`
	Role        string           `gorm:"size:30;not null" json:"role"`
	Content     string           `gorm:"type:text;not null" json:"content"`
	ContentType string           `gorm:"size:30;not null;default:'text'" json:"content_type"`
	Metadata    datatype.JSONMap `gorm:"type:jsonb;not null" json:"metadata"`
}

func (AgentMessage) TableName() string { return "agent_messages" }

type AgentRun struct {
	Base
	TraceID         string           `gorm:"size:80;not null;uniqueIndex" json:"trace_id"`
	SessionID       string           `gorm:"size:64;not null;index" json:"session_id"`
	UserID          string           `gorm:"size:64;not null;index:idx_agent_runs_user_status,priority:1" json:"user_id"`
	FamilyMemberID  string           `gorm:"size:64;index" json:"family_member_id,omitempty"`
	Intent          string           `gorm:"size:60;not null;index" json:"intent"`
	Status          string           `gorm:"size:30;not null;index:idx_agent_runs_user_status,priority:2" json:"status"`
	InputSnapshot   datatype.JSONMap `gorm:"type:jsonb;not null" json:"input"`
	ContextSnapshot datatype.JSONMap `gorm:"type:jsonb;not null" json:"context"`
	OutputSnapshot  datatype.JSONMap `gorm:"type:jsonb;not null" json:"output"`
	SafetyResult    datatype.JSONMap `gorm:"type:jsonb;not null" json:"safety_result"`
	Error           string           `gorm:"type:text;not null;default:''" json:"error,omitempty"`
	StartedAt       time.Time        `gorm:"not null;index" json:"started_at"`
	FinishedAt      *time.Time       `json:"finished_at,omitempty"`
}

func (AgentRun) TableName() string { return "agent_runs" }

type AgentStep struct {
	Base
	RunID     string           `gorm:"size:64;not null;index:idx_agent_steps_run_index,priority:1" json:"run_id"`
	StepIndex int              `gorm:"not null;index:idx_agent_steps_run_index,priority:2" json:"step_index"`
	StepType  string           `gorm:"size:60;not null" json:"step_type"`
	Status    string           `gorm:"size:30;not null" json:"status"`
	Input     datatype.JSONMap `gorm:"type:jsonb;not null" json:"input"`
	Output    datatype.JSONMap `gorm:"type:jsonb;not null" json:"output"`
	Error     string           `gorm:"type:text;not null;default:''" json:"error,omitempty"`
}

func (AgentStep) TableName() string { return "agent_steps" }

type AgentToolCall struct {
	Base
	RunID     string           `gorm:"size:64;not null;index" json:"run_id"`
	StepID    string           `gorm:"size:64;index" json:"step_id,omitempty"`
	ToolName  string           `gorm:"size:120;not null;index" json:"tool_name"`
	Arguments datatype.JSONMap `gorm:"type:jsonb;not null" json:"arguments"`
	Result    datatype.JSONMap `gorm:"type:jsonb;not null" json:"result"`
	Status    string           `gorm:"size:30;not null" json:"status"`
	LatencyMS int64            `gorm:"not null;default:0" json:"latency_ms"`
	Error     string           `gorm:"type:text;not null;default:''" json:"error,omitempty"`
}

func (AgentToolCall) TableName() string { return "agent_tool_calls" }
