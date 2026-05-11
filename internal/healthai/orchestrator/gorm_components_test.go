package orchestrator

import (
	"context"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/zhimma/grove/internal/datatype"
	"github.com/zhimma/grove/internal/model"
)

func TestGormFlowRegistryAndGovernance(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.AIFlowDefinition{}, &model.AIFlowRun{}))

	require.NoError(t, db.Create(&model.AIFlowDefinition{
		Code:        "report-analysis-v1",
		FlowType:    string(FlowReportAnalysis),
		Version:     "v1",
		Engine:      "eino",
		PromptCodes: datatype.JSONSlice{"report_parse"},
		SchemaCodes: datatype.JSONSlice{"report_parse_result"},
		ContextPolicy: datatype.JSONMap{
			"use_structured_facts": true,
			"use_health_memory":    true,
			"recent_message_limit": float64(8),
		},
		Status: "active",
	}).Error)

	orchestrator := New(
		NewGormFlowRegistry(db),
		EmptyContextEngine{},
		PassThroughFlowEngine{},
		NewGormGovernance(db),
	)

	result, err := orchestrator.RunFlow(context.Background(), RunRequest{
		TraceID:  "trace-db-1",
		FlowType: FlowReportAnalysis,
		UserID:   "user-1",
		Input:    datatype.JSONMap{"title": "检验报告"},
	})

	require.NoError(t, err)
	require.Equal(t, "succeeded", result.Status)

	var run model.AIFlowRun
	require.NoError(t, db.Where("trace_id = ?", "trace-db-1").First(&run).Error)
	require.Equal(t, "user-1", run.UserID)
	require.Equal(t, "report-analysis-v1", run.FlowCode)
	require.Equal(t, string(FlowReportAnalysis), run.FlowType)
}
