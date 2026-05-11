package orchestrator

import (
	"context"
	"time"

	"github.com/zhimma/grove/internal/datatype"
)

type FlowType string

const (
	FlowReportAnalysis   FlowType = "report_analysis"
	FlowHealthInput      FlowType = "health_input"
	FlowRAGQuestion      FlowType = "rag_question"
	FlowRiskExplanation  FlowType = "risk_explanation"
	FlowMemoryExtraction FlowType = "memory_extraction"
	FlowPeriodicReport   FlowType = "periodic_report"
)

type RunRequest struct {
	TraceID        string
	FlowType       FlowType
	UserID         string
	FamilyMemberID string
	MaterialID     string
	ConversationID string
	Input          datatype.JSONMap
	StartedAt      time.Time
}

type RunResult struct {
	TraceID          string
	FlowCode         string
	FlowType         FlowType
	FlowVersion      string
	Status           string
	Output           datatype.JSONMap
	ArchiveDrafts    []CandidateWrite
	MemoryCandidates []CandidateWrite
	Summaries        []CandidateWrite
	ModelCalls       []ModelCallSnapshot
	FinishedAt       time.Time
}

type CandidateWrite struct {
	Kind string
	Data datatype.JSONMap
}

type ModelCallSnapshot struct {
	TaskType         string
	Provider         string
	Model            string
	PromptVersion    string
	InputSnapshot    datatype.JSONMap
	OutputSnapshot   datatype.JSONMap
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
	LatencyMS        int64
	Status           string
	Error            string
}

type FlowSpec struct {
	Code          string
	Type          FlowType
	Version       string
	PromptCodes   []string
	SchemaCodes   []string
	ContextPolicy ContextPolicy
	Enabled       bool
}

type ContextPolicy struct {
	UseStructuredFacts bool
	UseHealthMemory    bool
	UsePersonalRAG     bool
	UsePublicKnowledge bool
	RecentMessageLimit int
}

type BuiltContext struct {
	StructuredFacts datatype.JSONMap
	MemoryItems     []datatype.JSONMap
	RAGChunks       []datatype.JSONMap
	RecentMessages  []datatype.JSONMap
}

type FlowRegistry interface {
	GetFlow(ctx context.Context, flowType FlowType) (FlowSpec, error)
}

type ContextEngine interface {
	Build(ctx context.Context, req RunRequest, policy ContextPolicy) (BuiltContext, error)
}

type FlowEngine interface {
	Run(ctx context.Context, spec FlowSpec, req RunRequest, builtCtx BuiltContext) (RunResult, error)
}

type Governance interface {
	ValidateOutput(ctx context.Context, spec FlowSpec, result RunResult) error
	LogTrace(ctx context.Context, req RunRequest, result RunResult, runErr error) error
}
