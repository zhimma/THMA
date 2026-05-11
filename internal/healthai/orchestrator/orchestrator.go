package orchestrator

import (
	"context"
	"time"
)

type Orchestrator struct {
	flows      FlowRegistry
	contexts   ContextEngine
	engine     FlowEngine
	governance Governance
	now        func() time.Time
}

func New(flows FlowRegistry, contexts ContextEngine, engine FlowEngine, governance Governance) *Orchestrator {
	return &Orchestrator{
		flows:      flows,
		contexts:   contexts,
		engine:     engine,
		governance: governance,
		now:        time.Now,
	}
}

func (o *Orchestrator) RunFlow(ctx context.Context, req RunRequest) (RunResult, error) {
	if req.StartedAt.IsZero() {
		req.StartedAt = o.now()
	}

	spec, err := o.flows.GetFlow(ctx, req.FlowType)
	if err != nil {
		o.logTrace(ctx, req, RunResult{}, err)
		return RunResult{}, err
	}

	builtCtx, err := o.contexts.Build(ctx, req, spec.ContextPolicy)
	if err != nil {
		o.logTrace(ctx, req, RunResult{}, err)
		return RunResult{}, err
	}

	result, err := o.engine.Run(ctx, spec, req, builtCtx)
	if err != nil {
		o.logTrace(ctx, req, result, err)
		return RunResult{}, err
	}
	result.FlowCode = spec.Code
	result.FlowVersion = spec.Version
	if result.FinishedAt.IsZero() {
		result.FinishedAt = o.now()
	}

	if err := o.governance.ValidateOutput(ctx, spec, result); err != nil {
		o.logTrace(ctx, req, result, err)
		return RunResult{}, err
	}
	if err := o.governance.LogTrace(ctx, req, result, nil); err != nil {
		return RunResult{}, err
	}
	return result, nil
}

func (o *Orchestrator) logTrace(ctx context.Context, req RunRequest, result RunResult, runErr error) {
	if o.governance == nil {
		return
	}
	_ = o.governance.LogTrace(ctx, req, result, runErr)
}
