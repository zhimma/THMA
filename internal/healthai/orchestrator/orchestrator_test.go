package orchestrator

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/zhimma/grove/internal/datatype"
)

func TestOrchestratorRunFlow(t *testing.T) {
	gov := &NoopGovernance{}
	o := New(
		StaticFlowRegistry{Flows: map[FlowType]FlowSpec{
			FlowReportAnalysis: {
				Code:    "report-analysis-v1",
				Type:    FlowReportAnalysis,
				Version: "v1",
				Enabled: true,
			},
		}},
		EmptyContextEngine{},
		PassThroughFlowEngine{},
		gov,
	)

	result, err := o.RunFlow(context.Background(), RunRequest{
		TraceID:  "trace-1",
		FlowType: FlowReportAnalysis,
		UserID:   "user-1",
		Input:    datatype.JSONMap{"title": "尿酸检查"},
	})

	require.NoError(t, err)
	require.Equal(t, "trace-1", result.TraceID)
	require.Equal(t, "succeeded", result.Status)
	require.Equal(t, "尿酸检查", result.Output["title"])
	require.Nil(t, gov.LastErr)
}
