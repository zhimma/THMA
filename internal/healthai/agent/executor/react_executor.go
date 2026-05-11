package executor

import (
	"context"
	"fmt"
	"time"

	"github.com/zhimma/grove/internal/healthai/agent/core"
)

// ReActExecutor ReAct 执行器实现
type ReActExecutor struct {
	planner core.Planner
}

// NewReActExecutor 创建新的 ReAct 执行器
func NewReActExecutor(planner core.Planner) *ReActExecutor {
	return &ReActExecutor{
		planner: planner,
	}
}

// Execute 执行 ReAct 循环
func (e *ReActExecutor) Execute(
	ctx context.Context,
	req core.ChatRequest,
	registry *core.ToolRegistry,
	maxSteps int,
) (core.ChatResponse, error) {
	startTime := time.Now()
	steps := []core.ReActStep{}
	toolCalls := []core.ToolCall{}
	evidence := []core.Evidence{}

	// ReAct 循环
	for stepNum := range maxSteps {
		// 1. 规划下一步
		step, err := e.planner.PlanNextStep(ctx, req, steps, registry.List())
		if err != nil {
			return core.ChatResponse{
				TraceID:   req.TraceID,
				Steps:     steps,
				ToolCalls: toolCalls,
				Evidence:  evidence,
				LatencyMS: time.Since(startTime).Milliseconds(),
			}, fmt.Errorf("planning failed: %w", err)
		}

		step.StepNumber = stepNum + 1
		step.Timestamp = time.Now()

		// 如果是最终答案，直接返回
		if step.IsFinal {
			steps = append(steps, step)
			return core.ChatResponse{
				TraceID:          req.TraceID,
				Intent:           e.inferIntent(steps),
				Answer:           step.Answer,
				Steps:            steps,
				ToolCalls:        toolCalls,
				SuggestedActions: e.generateSuggestedActions(steps),
				Evidence:         evidence,
				LatencyMS:        time.Since(startTime).Milliseconds(),
			}, nil
		}

		// 2. 执行工具
		toolCall, observation, callEvidence, err := e.executeTool(ctx, step.Action, registry)
		toolCall.StepNumber = step.StepNumber
		toolCalls = append(toolCalls, toolCall)

		// 收集 Evidence
		if callEvidence != nil {
			evidence = append(evidence, *callEvidence)
		}

		if err != nil {
			step.Observation = fmt.Sprintf("工具执行错误: %v", err)
			steps = append(steps, step)
			continue
		}

		step.Observation = observation
		steps = append(steps, step)

		// 检查是否需要继续（例如工具返回了终止信号）
		if e.shouldTerminate(toolCall) {
			break
		}
	}

	// 达到最大步数，生成总结回答
	answer := e.generateAnswerFromSteps(steps)

	return core.ChatResponse{
		TraceID:          req.TraceID,
		Intent:           e.inferIntent(steps),
		Answer:           answer,
		Steps:            steps,
		ToolCalls:        toolCalls,
		SuggestedActions: e.generateSuggestedActions(steps),
		Evidence:         evidence,
		LatencyMS:        time.Since(startTime).Milliseconds(),
	}, nil
}

// executeTool 执行工具调用
func (e *ReActExecutor) executeTool(
	ctx context.Context,
	action core.Action,
	registry *core.ToolRegistry,
) (core.ToolCall, string, *core.Evidence, error) {
	startTime := time.Now()

	// 获取工具
	tool, ok := registry.Get(action.ToolName)
	if !ok {
		return core.ToolCall{
			ToolName:  action.ToolName,
			Arguments: action.Arguments,
			Error:     fmt.Sprintf("工具 %s 不存在", action.ToolName),
			LatencyMS: time.Since(startTime).Milliseconds(),
		}, "", nil, fmt.Errorf("tool not found: %s", action.ToolName)
	}

	// 执行工具
	result, err := tool.Execute(ctx, action.Arguments)

	toolCall := core.ToolCall{
		ToolName:  action.ToolName,
		Arguments: action.Arguments,
		Result:    result,
		LatencyMS: time.Since(startTime).Milliseconds(),
	}

	if err != nil {
		toolCall.Error = err.Error()
		return toolCall, "", nil, err
	}

	// 生成观察结果
	observation := result.Summary
	if observation == "" {
		observation = e.formatResultForObservation(result)
	}

	// 提取 Evidence（如果工具返回了）
	evidence := e.extractEvidence(action.ToolName, result)

	return toolCall, observation, evidence, nil
}

// formatResultForObservation 格式化结果为观察文本
func (e *ReActExecutor) formatResultForObservation(result core.ToolResult) string {
	if len(result.Data) == 0 {
		return "执行完成，无返回数据"
	}

	// 简化表示
	return fmt.Sprintf("返回 %d 个字段的数据", len(result.Data))
}

// extractEvidence 从工具结果中提取 Evidence
func (e *ReActExecutor) extractEvidence(toolName string, result core.ToolResult) *core.Evidence {
	if len(result.Data) == 0 {
		return nil
	}

	// 检查是否有明确的 evidence 字段
	if evData, ok := result.Data["_evidence"]; ok {
		if evMap, ok := evData.(map[string]interface{}); ok {
			return &core.Evidence{
				Type:  getString(evMap, "type", toolName),
				ID:    getString(evMap, "id", ""),
				Title: getString(evMap, "title", ""),
				Data:  getMap(evMap, "data"),
			}
		}
	}

	// 根据工具类型自动推断 Evidence
	switch toolName {
	case "metric_trend", "health_metric_record":
		if metricCode, ok := result.Data["metric_code"].(string); ok {
			return &core.Evidence{
				Type:  "metric",
				ID:    metricCode,
				Title: getString(result.Data, "metric_name", "健康指标"),
				Data:  result.Data,
			}
		}
	case "archive_draft_list":
		return &core.Evidence{
			Type:  "archive",
			Title: "待确认归档",
			Data:  result.Data,
		}
	case "risk_check":
		return &core.Evidence{
			Type:  "risk",
			Title: "风险评估",
			Data:  result.Data,
		}
	}

	return nil
}

// getString 安全地从 map 获取字符串值
func getString(m map[string]interface{}, key, defaultVal string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return defaultVal
}

// getMap 安全地从 map 获取 map 值
func getMap(m map[string]interface{}, key string) map[string]interface{} {
	if v, ok := m[key].(map[string]interface{}); ok {
		return v
	}
	return nil
}

// shouldTerminate 判断是否终止循环
func (e *ReActExecutor) shouldTerminate(_ core.ToolCall) bool {
	// 可以基于工具返回的信号判断是否终止
	// 例如：如果工具返回了 final_answer 标志
	return false
}

// inferIntent 从执行步骤推断意图
func (e *ReActExecutor) inferIntent(steps []core.ReActStep) string {
	if len(steps) == 0 {
		return "unknown"
	}

	// 基于第一步的工具推断意图
	firstStep := steps[0]
	switch firstStep.Action.ToolName {
	case "metric_trend":
		return "trend_query"
	case "health_input_create", "health_metric_record":
		return "health_record"
	case "archive_draft_list", "archive_confirm":
		return "archive_confirm"
	case "risk_check":
		return "risk_followup"
	case "reminder_list", "reminder_create":
		return "reminder_create"
	case "family_switch":
		return "family_switch"
	case "rag_query":
		return "health_question"
	default:
		return "general"
	}
}

// generateSuggestedActions 生成建议的下一步行动
func (e *ReActExecutor) generateSuggestedActions(steps []core.ReActStep) []core.SuggestedAction {
	actions := []core.SuggestedAction{}

	if len(steps) == 0 {
		return actions
	}

	// 基于意图生成建议
	intent := e.inferIntent(steps)
	switch intent {
	case "trend_query":
		actions = append(actions, core.SuggestedAction{
			Type:  "view_detail",
			Label: "查看详细趋势",
		})
	case "health_record":
		actions = append(actions, core.SuggestedAction{
			Type:  "view_drafts",
			Label: "查看待确认记录",
		})
	case "archive_confirm":
		actions = append(actions, core.SuggestedAction{
			Type:  "confirm_all",
			Label: "确认全部",
		})
	}

	return actions
}

// generateAnswerFromSteps 从步骤生成最终回答
func (e *ReActExecutor) generateAnswerFromSteps(steps []core.ReActStep) string {
	if len(steps) == 0 {
		return "抱歉，我无法处理您的请求。"
	}

	// 收集所有观察结果
	var observations []string
	for _, step := range steps {
		if step.Observation != "" {
			observations = append(observations, step.Observation)
		}
	}

	// 简单拼接（实际应该使用 LLM 生成）
	if len(observations) > 0 {
		return "根据查询结果：" + observations[len(observations)-1]
	}

	return "处理完成。"
}
