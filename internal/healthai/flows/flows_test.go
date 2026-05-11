package flows

import (
	"context"
	"fmt"
	"testing"

	"github.com/zhimma/grove/internal/datatype"
)

// 模拟工具调用器
type mockToolInvoker struct{}

func (m *mockToolInvoker) Invoke(ctx context.Context, toolName string, args datatype.JSONMap) (datatype.JSONMap, error) {
	return datatype.JSONMap{
		"tool":   toolName,
		"status": "executed",
		"args":   args,
	}, nil
}

// 模拟模型调用器
type mockModelCaller struct{}

func (m *mockModelCaller) Call(ctx context.Context, taskType string, input datatype.JSONMap) (ModelCallResult, error) {
	return ModelCallResult{
		Output: datatype.JSONMap{
			"task_type": taskType,
			"status":    "completed",
		},
		TokensUsed: 100,
		LatencyMS:  500,
	}, nil
}

// TestFlowExecution 测试流程执行
func TestFlowExecution(t *testing.T) {
	// 创建注册表和引擎
	registry := DefaultRegistry()
	engine := NewSimpleEngine(registry, &mockToolInvoker{}, &mockModelCaller{})
	runner := NewFlowRunner(registry, engine)

	// 执行测试
	ctx := context.Background()
	result, err := runner.Run(ctx, FlowRAGQuestion, FlowRequest{
		FlowType: FlowRAGQuestion,
		UserID:   "test_user",
		Input: datatype.JSONMap{
			"question": "我的血压正常吗？",
		},
	})

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if result == nil {
		t.Fatal("Expected result, got nil")
	}

	if result.FlowType != FlowRAGQuestion {
		t.Errorf("Expected flow type %s, got %s", FlowRAGQuestion, result.FlowType)
	}

	if len(result.Steps) == 0 {
		t.Error("Expected steps in result")
	}

	t.Logf("Flow execution completed: %s", result.Status)
	t.Logf("Executed %d steps", len(result.Steps))
}

// TestFlowValidation 测试流程定义验证
func TestFlowValidation(t *testing.T) {
	// 测试有效的流程定义
	validFlow := &Flow{
		Code:        "test_flow_v1",
		Type:        FlowType("test"),
		Version:     "1.0.0",
		Description: "Test flow",
		Steps: []FlowStep{
			{Name: "step1", ToolName: "tool1"},
			{Name: "step2", ToolName: "tool2", DependsOn: []string{"step1"}},
		},
		Enabled: true,
	}

	if validFlow.Code == "" {
		t.Error("Flow code should not be empty")
	}

	if len(validFlow.Steps) != 2 {
		t.Errorf("Expected 2 steps, got %d", len(validFlow.Steps))
	}

	// 验证依赖关系
	if len(validFlow.Steps[1].DependsOn) != 1 || validFlow.Steps[1].DependsOn[0] != "step1" {
		t.Error("Step dependency not set correctly")
	}
}

// TestFlowRegistry 测试流程注册表
func TestFlowRegistry(t *testing.T) {
	registry := NewRegistry()

	// 注册流程
	flow := &Flow{
		Code:    "test_flow",
		Type:    FlowType("test"),
		Version: "1.0",
		Steps:   []FlowStep{},
		Enabled: true,
	}
	registry.Register(flow)

	// 获取流程
	retrieved, ok := registry.Get(FlowType("test"))
	if !ok {
		t.Error("Expected to find registered flow")
	}
	if retrieved.Code != "test_flow" {
		t.Errorf("Expected code 'test_flow', got '%s'", retrieved.Code)
	}

	// 获取不存在的流程
	_, ok = registry.Get(FlowType("nonexistent"))
	if ok {
		t.Error("Should not find non-existent flow")
	}

	// 列出所有流程
	flows := registry.List()
	if len(flows) != 1 {
		t.Errorf("Expected 1 flow in registry, got %d", len(flows))
	}
}

// TestDefaultRegistry 测试默认注册表
func TestDefaultRegistry(t *testing.T) {
	registry := DefaultRegistry()

	// 验证所有标准流程都已注册
	expectedFlows := []FlowType{
		FlowReportAnalysis,
		FlowHealthInput,
		FlowRAGQuestion,
		FlowRiskExplanation,
		FlowMemoryExtraction,
		FlowPeriodicReport,
	}

	for _, flowType := range expectedFlows {
		flow, ok := registry.Get(flowType)
		if !ok {
			t.Errorf("Expected flow type %s to be registered", flowType)
			continue
		}
		if !flow.Enabled {
			t.Errorf("Flow %s should be enabled", flowType)
		}
		t.Logf("Flow %s: %d steps", flowType, len(flow.Steps))
	}

	// 验证总共注册了6个流程
	flows := registry.List()
	if len(flows) != 6 {
		t.Errorf("Expected 6 flows in default registry, got %d", len(flows))
	}
}

// TestReportAnalysisFlow 测试报告解析流程
func TestReportAnalysisFlow(t *testing.T) {
	flow := ReportAnalysisFlow

	if flow.Code != "report_analysis_v1" {
		t.Errorf("Expected code 'report_analysis_v1', got '%s'", flow.Code)
	}

	if len(flow.Steps) != 6 {
		t.Errorf("Expected 6 steps, got %d", len(flow.Steps))
	}

	// 验证步骤依赖
	extractStep := flow.Steps[0]
	if extractStep.Name != "extract_text" {
		t.Error("First step should be 'extract_text'")
	}
	if !extractStep.Async {
		t.Error("extract_text should be async")
	}

	parseStep := flow.Steps[1]
	if parseStep.Name != "parse_metrics" {
		t.Error("Second step should be 'parse_metrics'")
	}
	if len(parseStep.DependsOn) != 1 || parseStep.DependsOn[0] != "extract_text" {
		t.Error("parse_metrics should depend on extract_text")
	}
}

// TestHealthInputFlow 测试健康输入流程
func TestHealthInputFlow(t *testing.T) {
	flow := HealthInputFlow

	if flow.Code != "health_input_v1" {
		t.Errorf("Expected code 'health_input_v1', got '%s'", flow.Code)
	}

	if len(flow.Steps) != 4 {
		t.Errorf("Expected 4 steps, got %d", len(flow.Steps))
	}

	// 验证上下文策略
	if !flow.ContextPolicy.UseStructuredFacts {
		t.Error("Should use structured facts")
	}
	if !flow.ContextPolicy.UseHealthMemory {
		t.Error("Should use health memory")
	}
}

// TestRAGQuestionFlow 测试RAG问答流程
func TestRAGQuestionFlow(t *testing.T) {
	flow := RAGQuestionFlow

	if flow.Code != "rag_question_v1" {
		t.Errorf("Expected code 'rag_question_v1', got '%s'", flow.Code)
	}

	if len(flow.Steps) != 4 {
		t.Errorf("Expected 4 steps, got %d", len(flow.Steps))
	}

	// 验证最后一步的依赖
	lastStep := flow.Steps[len(flow.Steps)-1]
	if lastStep.Name != "generate_answer" {
		t.Error("Last step should be 'generate_answer'")
	}
	if len(lastStep.DependsOn) != 3 {
		t.Errorf("generate_answer should have 3 dependencies, got %d", len(lastStep.DependsOn))
	}
}

// TestFlowRunner 测试流程运行器
func TestFlowRunner(t *testing.T) {
	registry := DefaultRegistry()
	engine := NewSimpleEngine(registry, &mockToolInvoker{}, &mockModelCaller{})
	runner := NewFlowRunner(registry, engine)

	// 测试运行存在的流程
	ctx := context.Background()
	result, err := runner.Run(ctx, FlowReportAnalysis, FlowRequest{
		FlowType:   FlowReportAnalysis,
		UserID:     "user_123",
		MaterialID: "mat_456",
		Input: datatype.JSONMap{
			"material_id": "mat_456",
		},
	})

	if err != nil {
		t.Fatalf("Run existing flow failed: %v", err)
	}
	if result.FlowCode != "report_analysis_v1" {
		t.Errorf("Expected flow code 'report_analysis_v1', got '%s'", result.FlowCode)
	}

	// 测试运行不存在的流程
	_, err = runner.Run(ctx, FlowType("nonexistent"), FlowRequest{
		FlowType: FlowType("nonexistent"),
		UserID:   "user_123",
	})

	if err == nil {
		t.Error("Should return error for non-existent flow")
	}

	// 测试运行禁用的流程
	disabledFlow := &Flow{
		Code:    "disabled_flow",
		Type:    FlowType("disabled"),
		Version: "1.0",
		Steps:   []FlowStep{},
		Enabled: false,
	}
	registry.Register(disabledFlow)

	_, err = runner.Run(ctx, FlowType("disabled"), FlowRequest{
		FlowType: FlowType("disabled"),
		UserID:   "user_123",
	})

	if err == nil {
		t.Error("Should return error for disabled flow")
	}
}

// TestSimplifiedOrchestrator 测试简化版 Orchestrator
func TestSimplifiedOrchestrator(t *testing.T) {
	registry := DefaultRegistry()
	engine := NewSimpleEngine(registry, &mockToolInvoker{}, &mockModelCaller{})
	orch := NewSimplifiedOrchestrator(registry, engine)

	ctx := context.Background()

	// 测试材料分析
	result, err := orch.RunMaterialAnalysis(ctx, "user_123", "mat_456", "体检报告内容")
	if err != nil {
		t.Logf("Material analysis error: %v", err)
	} else {
		t.Logf("Material analysis result: %s", result.Status)
	}

	// 测试健康输入
	result, err = orch.RunHealthInput(ctx, "user_123", "conv_789", "今天血压120/80")
	if err != nil {
		t.Logf("Health input error: %v", err)
	} else {
		t.Logf("Health input result: %s", result.Status)
	}

	// 测试RAG问答
	result, err = orch.RunRAGQuestion(ctx, "user_123", "conv_789", "尿酸多少算正常？")
	if err != nil {
		t.Logf("RAG question error: %v", err)
	} else {
		t.Logf("RAG question result: %s", result.Status)
	}
}

// ExampleFlowRunner_Run 展示流程执行示例
func ExampleFlowRunner_Run() {
	// 创建注册表和引擎
	registry := DefaultRegistry()
	engine := NewSimpleEngine(registry, &mockToolInvoker{}, &mockModelCaller{})
	runner := NewFlowRunner(registry, engine)

	// 执行RAG问答流程
	ctx := context.Background()
	result, err := runner.Run(ctx, FlowRAGQuestion, FlowRequest{
		FlowType: FlowRAGQuestion,
		UserID:   "user_123",
		Input: datatype.JSONMap{
			"question": "我的血压最近怎么样？",
		},
	})

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Flow completed: %s\n", result.Status)
	fmt.Printf("Executed %d steps\n", len(result.Steps))

	for i, step := range result.Steps {
		fmt.Printf("  Step %d: %s - %s\n", i+1, step.StepName, step.Status)
	}
}

// BenchmarkFlowExecution 流程执行性能基准测试
func BenchmarkFlowExecution(b *testing.B) {
	registry := DefaultRegistry()
	engine := NewSimpleEngine(registry, &mockToolInvoker{}, &mockModelCaller{})
	runner := NewFlowRunner(registry, engine)

	ctx := context.Background()
	req := FlowRequest{
		FlowType: FlowRAGQuestion,
		UserID:   "user_123",
		Input: datatype.JSONMap{
			"question": "测试问题",
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = runner.Run(ctx, FlowRAGQuestion, req)
	}
}
