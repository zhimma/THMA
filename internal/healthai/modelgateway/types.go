package modelgateway

import (
	"context"

	"github.com/zhimma/grove/internal/datatype"
)

type TextRequest struct {
	TraceID       string
	TaskType      string
	Model         string
	PromptVersion string
	Prompt        string
	Input         datatype.JSONMap
}

type TextResponse struct {
	Text       string
	JSON       datatype.JSONMap
	TokenUsage TokenUsage
}

type VisionRequest struct {
	TraceID       string
	TaskType      string
	Model         string
	PromptVersion string
	Prompt        string
	FileURL       string
	Input         datatype.JSONMap
}

type VisionResponse struct {
	Text       string
	JSON       datatype.JSONMap
	TokenUsage TokenUsage
}

type EmbeddingRequest struct {
	TraceID  string
	Model    string
	Texts    []string
	Metadata datatype.JSONMap
}

type EmbeddingResponse struct {
	Vectors [][]float32
}

type RerankRequest struct {
	TraceID   string
	Model     string
	Query     string
	Documents []string
	TopK      int
}

type RerankResponse struct {
	Results []RerankResult
}

type RerankResult struct {
	Index int
	Score float64
}

type TokenUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type Gateway interface {
	GenerateText(ctx context.Context, req TextRequest) (TextResponse, error)
	AnalyzeVision(ctx context.Context, req VisionRequest) (VisionResponse, error)
	Embed(ctx context.Context, req EmbeddingRequest) (EmbeddingResponse, error)
	Rerank(ctx context.Context, req RerankRequest) (RerankResponse, error)
}
