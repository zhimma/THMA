package flows

import (
	"context"
	"fmt"

	"github.com/zhimma/grove/internal/datatype"
	"github.com/zhimma/grove/internal/healthai/orchestrator"
)

// OrchestratorAdapter 将新 Flow 系统适配到现有的 orchestrator 接口
type OrchestratorAdapter struct {
	registry Registry
	runner   *FlowRunner
}

// NewOrchestratorAdapter 创建 orchestrator 适配器
func NewOrchestratorAdapter(registry Registry, engine Engine) *OrchestratorAdapter {
	runner := NewFlowRunner(registry, engine)
	return &OrchestratorAdapter{
		registry: registry,
		runner:   runner,
	}
}

// RunFlow 实现 orchestrator.FlowEngine 接口
func (a *OrchestratorAdapter) Run(ctx context.Context, spec orchestrator.FlowSpec, req orchestrator.RunRequest, builtCtx orchestrator.BuiltContext) (orchestrator.RunResult, error) {
	// 转换请求
	flowReq := a.convertRunRequest(req)

	// 获取 Flow
	_, ok := a.registry.Get(FlowType(spec.Type))
	if !ok {
		return orchestrator.RunResult{}, fmt.Errorf("flow type %s not found", spec.Type)
	}

	// 执行 Flow
	result, err := a.runner.Run(ctx, FlowType(spec.Type), flowReq)
	if err != nil {
		return orchestrator.RunResult{}, err
	}

	// 转换结果
	return a.convertRunResult(result), nil
}

// convertRunRequest 将 orchestrator.RunRequest 转换为 flows.FlowRequest
func (a *OrchestratorAdapter) convertRunRequest(req orchestrator.RunRequest) FlowRequest {
	input := datatype.JSONMap{}
	if req.Input != nil {
		for k, v := range req.Input {
			input[k] = v
		}
	}

	return FlowRequest{
		TraceID:        req.TraceID,
		FlowType:       FlowType(req.FlowType),
		UserID:         req.UserID,
		FamilyMemberID: req.FamilyMemberID,
		MaterialID:     req.MaterialID,
		ConversationID: req.ConversationID,
		Input:          input,
		StartedAt:      req.StartedAt,
	}
}

// convertRunResult 将 flows.FlowResult 转换为 orchestrator.RunResult
func (a *OrchestratorAdapter) convertRunResult(result *FlowResult) orchestrator.RunResult {
	output := datatype.JSONMap{}
	if result.Output != nil {
		for k, v := range result.Output {
			output[k] = v
		}
	}

	// 转换归档草稿
	archiveDrafts := make([]orchestrator.CandidateWrite, 0, len(result.ArchiveDrafts))
	for _, draft := range result.ArchiveDrafts {
		data := datatype.JSONMap{}
		if draft.Data != nil {
			for k, v := range draft.Data {
				data[k] = v
			}
		}
		archiveDrafts = append(archiveDrafts, orchestrator.CandidateWrite{
			Kind: draft.Kind,
			Data: data,
		})
	}

	// 转换记忆候选
	memoryCandidates := make([]orchestrator.CandidateWrite, 0, len(result.MemoryCandidates))
	for _, mem := range result.MemoryCandidates {
		data := datatype.JSONMap{}
		if mem.Data != nil {
			for k, v := range mem.Data {
				data[k] = v
			}
		}
		memoryCandidates = append(memoryCandidates, orchestrator.CandidateWrite{
			Kind: mem.Kind,
			Data: data,
		})
	}

	// 转换模型调用
	modelCalls := make([]orchestrator.ModelCallSnapshot, 0, len(result.ModelCalls))
	for _, call := range result.ModelCalls {
		inputSnap := datatype.JSONMap{}
		if call.InputSnapshot != nil {
			for k, v := range call.InputSnapshot {
				inputSnap[k] = v
			}
		}
		outputSnap := datatype.JSONMap{}
		if call.OutputSnapshot != nil {
			for k, v := range call.OutputSnapshot {
				outputSnap[k] = v
			}
		}
		modelCalls = append(modelCalls, orchestrator.ModelCallSnapshot{
			TaskType:         call.TaskType,
			Provider:         call.Provider,
			Model:            call.Model,
			PromptVersion:    call.PromptVersion,
			InputSnapshot:    inputSnap,
			OutputSnapshot:   outputSnap,
			PromptTokens:     call.PromptTokens,
			CompletionTokens: call.CompletionTokens,
			TotalTokens:      call.TotalTokens,
			LatencyMS:        call.LatencyMS,
			Status:           call.Status,
			Error:            call.Error,
		})
	}

	return orchestrator.RunResult{
		TraceID:          result.TraceID,
		FlowCode:         result.FlowCode,
		FlowType:         orchestrator.FlowType(result.FlowType),
		FlowVersion:      result.FlowVersion,
		Status:           result.Status,
		Output:           output,
		ArchiveDrafts:    archiveDrafts,
		MemoryCandidates: memoryCandidates,
		ModelCalls:       modelCalls,
		FinishedAt:       result.FinishedAt,
	}
}

// FlowRegistryAdapter 将新 flows.Registry 适配到 orchestrator.FlowRegistry 接口
type FlowRegistryAdapter struct {
	registry Registry
}

// NewFlowRegistryAdapter 创建注册表适配器
func NewFlowRegistryAdapter(registry Registry) *FlowRegistryAdapter {
	return &FlowRegistryAdapter{registry: registry}
}

// GetFlow 实现 orchestrator.FlowRegistry 接口
func (a *FlowRegistryAdapter) GetFlow(ctx context.Context, flowType orchestrator.FlowType) (orchestrator.FlowSpec, error) {
	flow, ok := a.registry.Get(FlowType(flowType))
	if !ok {
		return orchestrator.FlowSpec{}, fmt.Errorf("flow type %s not found", flowType)
	}

	// 转换 ContextPolicy
	contextPolicy := orchestrator.ContextPolicy{
		UseStructuredFacts: flow.ContextPolicy.UseStructuredFacts,
		UseHealthMemory:    flow.ContextPolicy.UseHealthMemory,
		UsePersonalRAG:     flow.ContextPolicy.UsePersonalRAG,
		UsePublicKnowledge: flow.ContextPolicy.UsePublicKnowledge,
		RecentMessageLimit: flow.ContextPolicy.RecentMessageLimit,
	}

	return orchestrator.FlowSpec{
		Code:          flow.Code,
		Type:          orchestrator.FlowType(flow.Type),
		Version:       flow.Version,
		PromptCodes:   []string{}, // 简化处理
		SchemaCodes:   []string{},
		ContextPolicy: contextPolicy,
		Enabled:       flow.Enabled,
	}, nil
}

// SimplifiedOrchestrator 简化版 orchestrator，使用新的 Flow 系统
type SimplifiedOrchestrator struct {
	runner *FlowRunner
}

// NewSimplifiedOrchestrator 创建简化版 orchestrator
func NewSimplifiedOrchestrator(registry Registry, engine Engine) *SimplifiedOrchestrator {
	return &SimplifiedOrchestrator{
		runner: NewFlowRunner(registry, engine),
	}
}

// RunFlow 执行流程
func (o *SimplifiedOrchestrator) RunFlow(ctx context.Context, flowType FlowType, req FlowRequest) (*FlowResult, error) {
	return o.runner.Run(ctx, flowType, req)
}

// RunMaterialAnalysis 执行材料分析流程（便捷方法）
func (o *SimplifiedOrchestrator) RunMaterialAnalysis(ctx context.Context, userID, materialID string, textContent string) (*FlowResult, error) {
	return o.runner.Run(ctx, FlowReportAnalysis, FlowRequest{
		FlowType:   FlowReportAnalysis,
		UserID:     userID,
		MaterialID: materialID,
		Input: datatype.JSONMap{
			"material_id":  materialID,
			"text_content": textContent,
		},
	})
}

// RunHealthInput 执行健康输入流程（便捷方法）
func (o *SimplifiedOrchestrator) RunHealthInput(ctx context.Context, userID, conversationID, text string) (*FlowResult, error) {
	return o.runner.Run(ctx, FlowHealthInput, FlowRequest{
		FlowType:       FlowHealthInput,
		UserID:         userID,
		ConversationID: conversationID,
		Input: datatype.JSONMap{
			"text": text,
		},
	})
}

// RunRAGQuestion 执行RAG问答流程（便捷方法）
func (o *SimplifiedOrchestrator) RunRAGQuestion(ctx context.Context, userID, conversationID, question string) (*FlowResult, error) {
	return o.runner.Run(ctx, FlowRAGQuestion, FlowRequest{
		FlowType:       FlowRAGQuestion,
		UserID:         userID,
		ConversationID: conversationID,
		Input: datatype.JSONMap{
			"question": question,
		},
	})
}
