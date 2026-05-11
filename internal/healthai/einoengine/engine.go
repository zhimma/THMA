package einoengine

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zhimma/grove/internal/datatype"
	"github.com/zhimma/grove/internal/healthai/modelgateway"
	"github.com/zhimma/grove/internal/healthai/orchestrator"
)

const (
	statusSucceeded = "succeeded"
	statusFailed    = "failed"

	providerName = "modelgateway"
)

type callMode string

const (
	callText       callMode = "text"
	callVisionAuto callMode = "vision_auto"
)

type flowRoute struct {
	taskType string
	mode     callMode
	prompt   string
}

var defaultRoutes = map[orchestrator.FlowType]flowRoute{
	orchestrator.FlowReportAnalysis: {
		taskType: string(orchestrator.FlowReportAnalysis),
		mode:     callVisionAuto,
		prompt:   "Analyze the health report or uploaded material. Return concise structured JSON with summary, extracted_json, risks, and recommendations when available.",
	},
	orchestrator.FlowHealthInput: {
		taskType: string(orchestrator.FlowHealthInput),
		mode:     callText,
		prompt:   "Parse the user's health input into structured health facts. Return concise structured JSON.",
	},
	orchestrator.FlowRiskExplanation: {
		taskType: string(orchestrator.FlowRiskExplanation),
		mode:     callText,
		prompt:   "Explain the health risk in plain language and include actionable next steps. Return concise structured JSON.",
	},
	orchestrator.FlowMemoryExtraction: {
		taskType: string(orchestrator.FlowMemoryExtraction),
		mode:     callText,
		prompt:   "Extract durable health memory candidates from the conversation or input. Return concise structured JSON.",
	},
}

type Engine struct {
	gateway modelgateway.Gateway
	routes  map[orchestrator.FlowType]flowRoute
	now     func() time.Time
}

var _ orchestrator.FlowEngine = (*Engine)(nil)

type Option func(*Engine)

// New returns a Go-native adapter for the planned Eino FlowEngine boundary.
// The package keeps all business callers behind orchestrator.FlowEngine so the
// internals can be swapped to the real Eino graph implementation later.
func New(gateway modelgateway.Gateway, opts ...Option) orchestrator.FlowEngine {
	engine := &Engine{
		gateway: gateway,
		routes:  cloneRoutes(defaultRoutes),
		now:     time.Now,
	}
	for _, opt := range opts {
		opt(engine)
	}
	return engine
}

func WithNow(now func() time.Time) Option {
	return func(e *Engine) {
		if now != nil {
			e.now = now
		}
	}
}

func WithRoute(flowType orchestrator.FlowType, taskType, prompt string) Option {
	return func(e *Engine) {
		route := e.routes[flowType]
		if strings.TrimSpace(taskType) != "" {
			route.taskType = strings.TrimSpace(taskType)
		}
		if strings.TrimSpace(prompt) != "" {
			route.prompt = strings.TrimSpace(prompt)
		}
		e.routes[flowType] = route
	}
}

func (e *Engine) Run(ctx context.Context, spec orchestrator.FlowSpec, req orchestrator.RunRequest, builtCtx orchestrator.BuiltContext) (orchestrator.RunResult, error) {
	if e == nil || e.gateway == nil {
		return orchestrator.RunResult{}, fmt.Errorf("einoengine: gateway is required")
	}

	flowType := spec.Type
	if flowType == "" {
		flowType = req.FlowType
	}
	route, ok := e.routes[flowType]
	if !ok {
		return orchestrator.RunResult{}, fmt.Errorf("einoengine: unsupported flow %q", flowType)
	}

	input := buildInput(req, builtCtx)
	started := e.now()
	output, call, err := e.callGateway(ctx, route, spec, req, input)
	call.LatencyMS = e.now().Sub(started).Milliseconds()

	result := orchestrator.RunResult{
		TraceID:     req.TraceID,
		FlowCode:    spec.Code,
		FlowType:    flowType,
		FlowVersion: spec.Version,
		Status:      statusSucceeded,
		Output:      output,
		ModelCalls:  []orchestrator.ModelCallSnapshot{call},
		FinishedAt:  e.now(),
	}
	if err != nil {
		result.Status = statusFailed
		result.Output = datatype.JSONMap{"trace_id": req.TraceID}
		result.ModelCalls[0].Status = statusFailed
		result.ModelCalls[0].Error = err.Error()
		return result, err
	}

	attachCandidateWrites(&result)
	return result, nil
}

func (e *Engine) callGateway(ctx context.Context, route flowRoute, spec orchestrator.FlowSpec, req orchestrator.RunRequest, input datatype.JSONMap) (datatype.JSONMap, orchestrator.ModelCallSnapshot, error) {
	call := orchestrator.ModelCallSnapshot{
		TaskType:      route.taskType,
		Provider:      providerName,
		PromptVersion: promptVersion(spec),
		InputSnapshot: input,
		Status:        statusSucceeded,
	}

	if route.mode == callVisionAuto {
		if fileURL := firstString(input, "image_url", "file_url", "fileURL", "storage_url", "url"); fileURL != "" {
			resp, err := e.gateway.AnalyzeVision(ctx, modelgateway.VisionRequest{
				TraceID:       req.TraceID,
				TaskType:      route.taskType,
				PromptVersion: call.PromptVersion,
				Prompt:        route.prompt,
				FileURL:       fileURL,
				Input:         input,
			})
			call.OutputSnapshot = responseMap(resp.Text, resp.JSON)
			call.PromptTokens = resp.TokenUsage.PromptTokens
			call.CompletionTokens = resp.TokenUsage.CompletionTokens
			call.TotalTokens = resp.TokenUsage.TotalTokens
			return normalizeOutput(resp.Text, resp.JSON), call, err
		}
	}

	resp, err := e.gateway.GenerateText(ctx, modelgateway.TextRequest{
		TraceID:       req.TraceID,
		TaskType:      route.taskType,
		PromptVersion: call.PromptVersion,
		Prompt:        route.prompt,
		Input:         input,
	})
	call.OutputSnapshot = responseMap(resp.Text, resp.JSON)
	call.PromptTokens = resp.TokenUsage.PromptTokens
	call.CompletionTokens = resp.TokenUsage.CompletionTokens
	call.TotalTokens = resp.TokenUsage.TotalTokens
	return normalizeOutput(resp.Text, resp.JSON), call, err
}

func buildInput(req orchestrator.RunRequest, builtCtx orchestrator.BuiltContext) datatype.JSONMap {
	input := cloneMap(req.Input)
	input["trace_id"] = req.TraceID
	input["flow_type"] = string(req.FlowType)
	input["user_id"] = req.UserID
	input["family_member_id"] = req.FamilyMemberID
	input["material_id"] = req.MaterialID
	input["conversation_id"] = req.ConversationID
	input["context"] = datatype.JSONMap{
		"structured_facts": builtCtx.StructuredFacts,
		"memory_items":     builtCtx.MemoryItems,
		"rag_chunks":       builtCtx.RAGChunks,
		"recent_messages":  builtCtx.RecentMessages,
	}
	return input
}

func normalizeOutput(text string, structured datatype.JSONMap) datatype.JSONMap {
	output := cloneMap(structured)
	if strings.TrimSpace(text) != "" {
		output["raw_output"] = text
	}
	if _, ok := output["summary"]; !ok {
		if value := firstString(output, "text", "message", "explanation"); value != "" {
			output["summary"] = value
		} else if strings.TrimSpace(text) != "" {
			output["summary"] = text
		}
	}
	if _, ok := output["extracted_json"]; !ok {
		output["extracted_json"] = cloneMap(structured)
	}
	if output == nil {
		return datatype.JSONMap{}
	}
	return output
}

func responseMap(text string, structured datatype.JSONMap) datatype.JSONMap {
	output := cloneMap(structured)
	if strings.TrimSpace(text) != "" {
		output["raw_output"] = text
	}
	return output
}

func attachCandidateWrites(result *orchestrator.RunResult) {
	if result == nil {
		return
	}

	data := cloneMap(result.Output)
	switch result.FlowType {
	case orchestrator.FlowReportAnalysis, orchestrator.FlowHealthInput:
		result.ArchiveDrafts = append(result.ArchiveDrafts, orchestrator.CandidateWrite{
			Kind: "archive_draft",
			Data: data,
		})
	case orchestrator.FlowMemoryExtraction:
		result.MemoryCandidates = append(result.MemoryCandidates, orchestrator.CandidateWrite{
			Kind: "memory_candidate",
			Data: data,
		})
	case orchestrator.FlowRiskExplanation:
		result.Summaries = append(result.Summaries, orchestrator.CandidateWrite{
			Kind: "risk_summary",
			Data: data,
		})
	}
}

func promptVersion(spec orchestrator.FlowSpec) string {
	if spec.Version != "" {
		return spec.Version
	}
	return "v1"
}

func firstString(values datatype.JSONMap, keys ...string) string {
	for _, key := range keys {
		raw, ok := values[key]
		if !ok {
			continue
		}
		switch v := raw.(type) {
		case string:
			if trimmed := strings.TrimSpace(v); trimmed != "" {
				return trimmed
			}
		}
	}
	return ""
}

func cloneMap(values datatype.JSONMap) datatype.JSONMap {
	if values == nil {
		return datatype.JSONMap{}
	}
	cloned := make(datatype.JSONMap, len(values))
	for key, value := range values {
		cloned[key] = value
	}
	return cloned
}

func cloneRoutes(values map[orchestrator.FlowType]flowRoute) map[orchestrator.FlowType]flowRoute {
	cloned := make(map[orchestrator.FlowType]flowRoute, len(values))
	for key, value := range values {
		cloned[key] = value
	}
	return cloned
}
