package einoengine

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/zhimma/grove/internal/datatype"
	"github.com/zhimma/grove/internal/healthai/modelgateway"
	"github.com/zhimma/grove/internal/healthai/orchestrator"
)

func TestNewReturnsFlowEngine(t *testing.T) {
	t.Parallel()

	var engine orchestrator.FlowEngine = New(&recordingGateway{})
	require.NotNil(t, engine)
}

func TestEngineRoutesSupportedFlowsToGateway(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		flowType     orchestrator.FlowType
		input        datatype.JSONMap
		wantTextTask string
		wantVision   bool
		wantOutput   string
	}{
		{
			name:         "health input",
			flowType:     orchestrator.FlowHealthInput,
			input:        datatype.JSONMap{"text_content": "早餐后血糖 8.2"},
			wantTextTask: "health_input",
			wantOutput:   "health input parsed",
		},
		{
			name:         "risk explanation",
			flowType:     orchestrator.FlowRiskExplanation,
			input:        datatype.JSONMap{"risk_code": "high_uric_acid"},
			wantTextTask: "risk_explanation",
			wantOutput:   "risk explained",
		},
		{
			name:         "memory extraction",
			flowType:     orchestrator.FlowMemoryExtraction,
			input:        datatype.JSONMap{"message": "我对青霉素过敏"},
			wantTextTask: "memory_extraction",
			wantOutput:   "memory extracted",
		},
		{
			name:       "report analysis with image",
			flowType:   orchestrator.FlowReportAnalysis,
			input:      datatype.JSONMap{"title": "检验报告", "storage_url": "https://example.test/report.png"},
			wantVision: true,
			wantOutput: "report analyzed",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gateway := &recordingGateway{}
			engine := New(gateway)

			result, err := engine.Run(context.Background(), orchestrator.FlowSpec{
				Code:    "flow-" + string(tt.flowType),
				Type:    tt.flowType,
				Version: "v1",
				Enabled: true,
			}, orchestrator.RunRequest{
				TraceID:  "trace-" + string(tt.flowType),
				FlowType: tt.flowType,
				UserID:   "user-1",
				Input:    tt.input,
			}, orchestrator.BuiltContext{
				StructuredFacts: datatype.JSONMap{"age": float64(39)},
				MemoryItems:     []datatype.JSONMap{{"kind": "allergy", "value": "青霉素"}},
			})

			require.NoError(t, err)
			require.Equal(t, "succeeded", result.Status)
			require.Equal(t, tt.flowType, result.FlowType)
			require.Equal(t, tt.wantOutput, result.Output["summary"])
			require.Len(t, result.ModelCalls, 1)
			require.Equal(t, string(tt.flowType), result.ModelCalls[0].TaskType)

			if tt.wantVision {
				require.Len(t, gateway.visionRequests, 1)
				require.Empty(t, gateway.textRequests)
				require.Equal(t, "https://example.test/report.png", gateway.visionRequests[0].FileURL)
				return
			}
			require.Len(t, gateway.textRequests, 1)
			require.Empty(t, gateway.visionRequests)
			require.Equal(t, tt.wantTextTask, gateway.textRequests[0].TaskType)
			require.Contains(t, gateway.textRequests[0].Input, "context")
		})
	}
}

func TestEngineBuildsCandidateWritesForSpecializedFlows(t *testing.T) {
	t.Parallel()

	gateway := &recordingGateway{}
	engine := New(gateway)

	memory, err := engine.Run(context.Background(), orchestrator.FlowSpec{
		Type:    orchestrator.FlowMemoryExtraction,
		Version: "v1",
		Enabled: true,
	}, orchestrator.RunRequest{
		TraceID:  "trace-memory",
		FlowType: orchestrator.FlowMemoryExtraction,
		Input:    datatype.JSONMap{"message": "长期低盐饮食"},
	}, orchestrator.BuiltContext{})
	require.NoError(t, err)
	require.Len(t, memory.MemoryCandidates, 1)
	require.Equal(t, "memory_candidate", memory.MemoryCandidates[0].Kind)

	report, err := engine.Run(context.Background(), orchestrator.FlowSpec{
		Type:    orchestrator.FlowReportAnalysis,
		Version: "v1",
		Enabled: true,
	}, orchestrator.RunRequest{
		TraceID:  "trace-report",
		FlowType: orchestrator.FlowReportAnalysis,
		Input:    datatype.JSONMap{"text_content": "尿酸 530"},
	}, orchestrator.BuiltContext{})
	require.NoError(t, err)
	require.Len(t, report.ArchiveDrafts, 1)
	require.Equal(t, "archive_draft", report.ArchiveDrafts[0].Kind)
}

func TestEngineRejectsUnsupportedFlow(t *testing.T) {
	t.Parallel()

	engine := New(&recordingGateway{})

	_, err := engine.Run(context.Background(), orchestrator.FlowSpec{
		Type:    orchestrator.FlowRAGQuestion,
		Version: "v1",
		Enabled: true,
	}, orchestrator.RunRequest{TraceID: "trace-rag"}, orchestrator.BuiltContext{})

	require.Error(t, err)
	require.ErrorContains(t, err, "unsupported flow")
}

type recordingGateway struct {
	textRequests   []modelgateway.TextRequest
	visionRequests []modelgateway.VisionRequest
}

func (g *recordingGateway) GenerateText(ctx context.Context, req modelgateway.TextRequest) (modelgateway.TextResponse, error) {
	g.textRequests = append(g.textRequests, req)

	switch req.TaskType {
	case "health_input":
		return modelgateway.TextResponse{Text: "health input parsed", JSON: datatype.JSONMap{"summary": "health input parsed"}}, nil
	case "risk_explanation":
		return modelgateway.TextResponse{Text: "risk explained", JSON: datatype.JSONMap{"summary": "risk explained"}}, nil
	case "memory_extraction":
		return modelgateway.TextResponse{Text: "memory extracted", JSON: datatype.JSONMap{"summary": "memory extracted"}}, nil
	case "report_analysis":
		return modelgateway.TextResponse{Text: "report analyzed", JSON: datatype.JSONMap{"summary": "report analyzed"}}, nil
	default:
		return modelgateway.TextResponse{Text: "unknown", JSON: datatype.JSONMap{"summary": "unknown"}}, nil
	}
}

func (g *recordingGateway) AnalyzeVision(ctx context.Context, req modelgateway.VisionRequest) (modelgateway.VisionResponse, error) {
	g.visionRequests = append(g.visionRequests, req)
	return modelgateway.VisionResponse{Text: "report analyzed", JSON: datatype.JSONMap{"summary": "report analyzed"}}, nil
}

func (g *recordingGateway) Embed(ctx context.Context, req modelgateway.EmbeddingRequest) (modelgateway.EmbeddingResponse, error) {
	return modelgateway.EmbeddingResponse{}, nil
}

func (g *recordingGateway) Rerank(ctx context.Context, req modelgateway.RerankRequest) (modelgateway.RerankResponse, error) {
	return modelgateway.RerankResponse{}, nil
}
