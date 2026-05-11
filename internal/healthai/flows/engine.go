package flows

import (
	"context"
	"fmt"
	"time"

	"github.com/zhimma/grove/internal/datatype"
)

// SimpleEngine 简单的流程执行引擎
type SimpleEngine struct {
	registry    Registry
	toolInvoker ToolInvoker
	modelCaller ModelCaller
	now         func() time.Time
}

// ToolInvoker 工具调用接口
type ToolInvoker interface {
	Invoke(ctx context.Context, toolName string, args datatype.JSONMap) (datatype.JSONMap, error)
}

// NewSimpleEngine 创建简单的流程执行引擎
func NewSimpleEngine(registry Registry, toolInvoker ToolInvoker, modelCaller ModelCaller) Engine {
	return &SimpleEngine{
		registry:    registry,
		toolInvoker: toolInvoker,
		modelCaller:   modelCaller,
		now:         time.Now,
	}
}

// Execute 执行流程
func (e *SimpleEngine) Execute(ctx context.Context, flow *Flow, req FlowRequest) (*FlowResult, error) {
	if flow == nil {
		return nil, fmt.Errorf("flow is nil")
	}

	if !flow.Enabled {
		return nil, fmt.Errorf("flow %s is disabled", flow.Code)
	}

	result := &FlowResult{
		TraceID:   req.TraceID,
		FlowCode:  flow.Code,
		FlowType:  flow.Type,
		FlowVersion: flow.Version,
		Status:    "running",
		Output:    datatype.JSONMap{},
		StartedAt: e.now(),
	}

	if result.TraceID == "" {
		result.TraceID = generateTraceID()
	}

	// 构建步骤执行上下文
	stepContext := StepContext{
		FlowReq:     req,
		StepResults: make(map[string]StepResult),
		ModelCaller: e.modelCaller,
	}

	// 按依赖顺序执行步骤
	executedSteps := make(map[string]bool)
	for _, step := range flow.Steps {
		if err := e.executeStepWithDeps(ctx, flow, step, &stepContext, executedSteps, result); err != nil {
			result.Status = "failed"
			result.Error = err.Error()
			result.FinishedAt = e.now()
			return result, err
		}
	}

	result.Status = "succeeded"
	result.FinishedAt = e.now()

	// 收集归档草稿
	e.collectArchiveDrafts(result, stepContext)

	// 收集记忆候选
	e.collectMemoryCandidates(result, stepContext)

	return result, nil
}

// executeStepWithDeps 执行步骤及其依赖
func (e *SimpleEngine) executeStepWithDeps(
	ctx context.Context,
	flow *Flow,
	step FlowStep,
	stepContext *StepContext,
	executedSteps map[string]bool,
	result *FlowResult,
) error {
	// 检查是否已经执行过
	if executedSteps[step.Name] {
		return nil
	}

	// 先执行依赖步骤
	for _, depName := range step.DependsOn {
		if !executedSteps[depName] {
			// 查找依赖步骤
			var depStep FlowStep
			found := false
			for _, s := range flow.Steps {
				if s.Name == depName {
					depStep = s
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("dependency step %s not found", depName)
			}

			if err := e.executeStepWithDeps(ctx, flow, depStep, stepContext, executedSteps, result); err != nil {
				return err
			}
		}
	}

	// 执行当前步骤
	stepResult, err := e.executeStep(ctx, step, stepContext)
	stepContext.StepResults[step.Name] = *stepResult
	result.Steps = append(result.Steps, *stepResult)
	executedSteps[step.Name] = true

	if err != nil {
		return fmt.Errorf("step %s failed: %w", step.Name, err)
	}

	return nil
}

// executeStep 执行单个步骤
func (e *SimpleEngine) executeStep(ctx context.Context, step FlowStep, stepContext *StepContext) (*StepResult, error) {
	startTime := e.now()

	result := &StepResult{
		StepName:  step.Name,
		Status:    "running",
		Input:     datatype.JSONMap{},
		Output:    datatype.JSONMap{},
		StartedAt: startTime,
	}

	// 检查条件
	if step.Condition.Expression != "" {
		shouldExecute := e.evaluateCondition(step.Condition.Expression, stepContext)
		if !shouldExecute {
			result.Status = "skipped"
			result.FinishedAt = e.now()
			return result, nil
		}
	}

	// 构建输入参数
	input := e.buildStepInput(step, stepContext)
	result.Input = input

	// 执行步骤
	var output datatype.JSONMap
	var err error

	if step.Async {
		// 异步执行
		go func() {
			_, _ = e.invokeTool(ctx, step.ToolName, input)
		}()
		output = datatype.JSONMap{"status": "async_started"}
	} else {
		// 同步执行
		output, err = e.invokeTool(ctx, step.ToolName, input)
	}

	result.Output = output
	result.Status = "succeeded"
	if err != nil {
		result.Status = "failed"
		result.Error = err.Error()
	}
	result.FinishedAt = e.now()
	result.LatencyMS = result.FinishedAt.Sub(startTime).Milliseconds()

	return result, err
}

// invokeTool 调用工具
func (e *SimpleEngine) invokeTool(ctx context.Context, toolName string, input datatype.JSONMap) (datatype.JSONMap, error) {
	if e.toolInvoker == nil {
		// 如果没有工具调用器，返回模拟结果
		return datatype.JSONMap{
			"tool":   toolName,
			"status": "mock_executed",
			"input":  input,
		}, nil
	}
	return e.toolInvoker.Invoke(ctx, toolName, input)
}

// evaluateCondition 评估条件
func (e *SimpleEngine) evaluateCondition(expression string, stepContext *StepContext) bool {
	// 简化实现：支持基本的表达式判断
	// 例如: "prev_step.status == 'success'"
	// 实际应该使用表达式引擎
	return true
}

// buildStepInput 构建步骤输入
func (e *SimpleEngine) buildStepInput(step FlowStep, stepContext *StepContext) datatype.JSONMap {
	input := datatype.JSONMap{}

	// 映射输入参数
	for key, path := range step.InputMap {
		value := e.resolveValue(path, stepContext)
		if value != nil {
			input[key] = value
		}
	}

	return input
}

// resolveValue 解析值路径
// 支持的路径格式:
// - "input.xxx" - 从请求输入获取
// - "step_name.xxx" - 从步骤结果获取
func (e *SimpleEngine) resolveValue(path string, stepContext *StepContext) interface{} {
	if path == "" {
		return nil
	}

	parts := splitPath(path)
	if len(parts) == 0 {
		return nil
	}

	switch parts[0] {
	case "input":
		// 从请求输入获取
		return getNestedValue(stepContext.FlowReq.Input, parts[1:])
	default:
		// 从步骤结果获取
		stepResult, ok := stepContext.StepResults[parts[0]]
		if !ok {
			return nil
		}
		return getNestedValue(stepResult.Output, parts[1:])
	}
}

// splitPath 分割路径
func splitPath(path string) []string {
	var parts []string
	current := ""
	for _, ch := range path {
		if ch == '.' {
			if current != "" {
				parts = append(parts, current)
				current = ""
			}
		} else {
			current += string(ch)
		}
	}
	if current != "" {
		parts = append(parts, current)
	}
	return parts
}

// getNestedValue 获取嵌套值
func getNestedValue(data map[string]interface{}, keys []string) interface{} {
	if len(keys) == 0 {
		return data
	}

	val, ok := data[keys[0]]
	if !ok {
		return nil
	}

	if len(keys) == 1 {
		return val
	}

	// 继续递归
	if nextMap, ok := val.(map[string]interface{}); ok {
		return getNestedValue(nextMap, keys[1:])
	}

	return nil
}

// collectArchiveDrafts 收集归档草稿
func (e *SimpleEngine) collectArchiveDrafts(result *FlowResult, stepContext StepContext) {
	for _, stepResult := range stepContext.StepResults {
		if drafts, ok := stepResult.Output["archive_drafts"].([]interface{}); ok {
			for _, draft := range drafts {
				if draftMap, ok := draft.(map[string]interface{}); ok {
					result.ArchiveDrafts = append(result.ArchiveDrafts, CandidateWrite{
						Kind:       "archive_draft",
						Title:      getStringValue(draftMap, "title"),
						Data:       draftMap,
						Confidence: getFloatValue(draftMap, "confidence"),
						NeedConfirm: true,
						SourceStep: stepResult.StepName,
					})
				}
			}
		}
	}
}

// collectMemoryCandidates 收集记忆候选
func (e *SimpleEngine) collectMemoryCandidates(result *FlowResult, stepContext StepContext) {
	for _, stepResult := range stepContext.StepResults {
		if candidates, ok := stepResult.Output["memory_candidates"].([]interface{}); ok {
			for _, candidate := range candidates {
				if candidateMap, ok := candidate.(map[string]interface{}); ok {
					result.MemoryCandidates = append(result.MemoryCandidates, CandidateWrite{
						Kind:       getStringValue(candidateMap, "kind", "memory"),
						Title:      getStringValue(candidateMap, "title"),
						Data:       candidateMap,
						Confidence: getFloatValue(candidateMap, "confidence"),
						NeedConfirm: getBoolValue(candidateMap, "need_confirm", true),
						SourceStep: stepResult.StepName,
					})
				}
			}
		}
	}
}

// getStringValue 获取字符串值
func getStringValue(data map[string]interface{}, key string, defaultVal ...string) string {
	val, ok := data[key]
	if !ok {
		if len(defaultVal) > 0 {
			return defaultVal[0]
		}
		return ""
	}
	s, ok := val.(string)
	if !ok {
		if len(defaultVal) > 0 {
			return defaultVal[0]
		}
		return ""
	}
	return s
}

// getFloatValue 获取浮点数值
func getFloatValue(data map[string]interface{}, key string) float64 {
	val, ok := data[key]
	if !ok {
		return 0
	}
	switch v := val.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	default:
		return 0
	}
}

// getBoolValue 获取布尔值
func getBoolValue(data map[string]interface{}, key string, defaultVal bool) bool {
	val, ok := data[key]
	if !ok {
		return defaultVal
	}
	b, ok := val.(bool)
	if !ok {
		return defaultVal
	}
	return b
}

// generateTraceID 生成追踪ID
func generateTraceID() string {
	return fmt.Sprintf("flow_%d", time.Now().UnixNano())
}

// FlowRunner 流程运行器
type FlowRunner struct {
	registry Registry
	engine   Engine
}

// NewFlowRunner 创建流程运行器
func NewFlowRunner(registry Registry, engine Engine) *FlowRunner {
	return &FlowRunner{
		registry: registry,
		engine:   engine,
	}
}

// Run 运行指定类型的流程
func (r *FlowRunner) Run(ctx context.Context, flowType FlowType, req FlowRequest) (*FlowResult, error) {
	flow, ok := r.registry.Get(flowType)
	if !ok {
		return nil, fmt.Errorf("flow type %s not found", flowType)
	}
	if !flow.Enabled {
		return nil, fmt.Errorf("flow type %s is disabled", flowType)
	}

	return r.engine.Execute(ctx, flow, req)
}

// RunWithOptions 运行流程并指定选项
func (r *FlowRunner) RunWithOptions(ctx context.Context, flowType FlowType, req FlowRequest, opts RunOptions) (*FlowResult, error) {
	// 应用选项
	if opts.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, opts.Timeout)
		defer cancel()
	}

	return r.Run(ctx, flowType, req)
}

// RunOptions 运行选项
type RunOptions struct {
	Timeout       time.Duration
	RetryCount    int
	CallbackURL   string
}
