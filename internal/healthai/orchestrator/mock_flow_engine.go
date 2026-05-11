package orchestrator

import (
	"context"
	"fmt"
)

type StaticFlowRegistry struct {
	Flows map[FlowType]FlowSpec
}

func (r StaticFlowRegistry) GetFlow(ctx context.Context, flowType FlowType) (FlowSpec, error) {
	spec, ok := r.Flows[flowType]
	if !ok || !spec.Enabled {
		return FlowSpec{}, fmt.Errorf("flow %s is not available", flowType)
	}
	return spec, nil
}

type EmptyContextEngine struct{}

func (EmptyContextEngine) Build(ctx context.Context, req RunRequest, policy ContextPolicy) (BuiltContext, error) {
	return BuiltContext{}, nil
}

type PassThroughFlowEngine struct{}

func (PassThroughFlowEngine) Run(ctx context.Context, spec FlowSpec, req RunRequest, builtCtx BuiltContext) (RunResult, error) {
	return RunResult{
		TraceID:  req.TraceID,
		FlowType: spec.Type,
		Status:   "succeeded",
		Output:   req.Input,
	}, nil
}

type NoopGovernance struct {
	LastErr error
}

func (g *NoopGovernance) ValidateOutput(ctx context.Context, spec FlowSpec, result RunResult) error {
	return nil
}

func (g *NoopGovernance) LogTrace(ctx context.Context, req RunRequest, result RunResult, runErr error) error {
	g.LastErr = runErr
	return nil
}
