package governance

import (
	"context"

	"github.com/zhimma/grove/internal/datatype"
)

type OutputValidator interface {
	Validate(ctx context.Context, schemaCode, schemaVersion string, output datatype.JSONMap) error
}

type SafetyGuard interface {
	CheckInput(ctx context.Context, taskType string, input datatype.JSONMap) error
	CheckOutput(ctx context.Context, taskType string, output datatype.JSONMap) error
}

type TraceLogger interface {
	LogFlowRun(ctx context.Context, run FlowRunLog) error
	LogModelCall(ctx context.Context, call ModelCallLog) error
}

type FlowRunLog struct {
	TraceID  string
	FlowCode string
	Version  string
	Status   string
	Input    datatype.JSONMap
	Output   datatype.JSONMap
	Error    string
}

type ModelCallLog struct {
	TraceID       string
	TaskType      string
	Provider      string
	Model         string
	PromptVersion string
	Input         datatype.JSONMap
	Output        datatype.JSONMap
	Error         string
}
