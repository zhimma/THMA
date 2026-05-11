package flows

import (
	"context"
	"time"

	"github.com/zhimma/grove/internal/datatype"
)

// FlowType 流程类型
type FlowType string

const (
	FlowReportAnalysis   FlowType = "report_analysis"   // 报告解析流程
	FlowHealthInput      FlowType = "health_input"      // 健康记录流程
	FlowRAGQuestion      FlowType = "rag_question"      // RAG问答流程
	FlowRiskExplanation  FlowType = "risk_explanation"  // 风险解释流程
	FlowMemoryExtraction FlowType = "memory_extraction" // 记忆提取流程
	FlowPeriodicReport   FlowType = "periodic_report"   // 周期报告流程
)

// Flow 流程定义
type Flow struct {
	Code          string         // 流程代码
	Type          FlowType       // 流程类型
	Version       string         // 版本号
	Description   string         // 描述
	Steps         []FlowStep     // 执行步骤
	ContextPolicy ContextPolicy  // 上下文策略
	Enabled       bool           // 是否启用
}

// FlowStep 流程步骤
type FlowStep struct {
	Name        string            // 步骤名称
	ToolName    string            // 调用的工具名称
	DependsOn   []string          // 依赖的步骤名称
	Async       bool              // 是否异步执行
	Condition   StepCondition     // 执行条件
	InputMap    map[string]string // 输入映射 (从前序步骤结果提取)
	OutputKey   string            // 输出存储键
	RetryPolicy RetryPolicy       // 重试策略
}

// StepCondition 步骤执行条件
type StepCondition struct {
	Expression string // 条件表达式，支持简单的逻辑判断
	// 例如: "prev_step.status == 'success'"
}

// RetryPolicy 重试策略
type RetryPolicy struct {
	MaxRetries  int           // 最大重试次数
	RetryDelay  time.Duration // 重试间隔
	BackoffType string        // 退避类型: fixed, exponential
}

// ContextPolicy 上下文策略
type ContextPolicy struct {
	UseStructuredFacts bool // 使用结构化健康事实
	UseHealthMemory    bool // 使用健康记忆
	UsePersonalRAG     bool // 使用个人RAG
	UsePublicKnowledge bool // 使用公共知识库
	RecentMessageLimit int  // 最近消息数量限制
}

// FlowRequest 流程执行请求
type FlowRequest struct {
	TraceID        string
	FlowType       FlowType
	UserID         string
	FamilyMemberID string
	MaterialID     string
	ConversationID string
	Input          datatype.JSONMap
	StartedAt      time.Time
}

// FlowResult 流程执行结果
type FlowResult struct {
	TraceID          string
	FlowCode         string
	FlowType         FlowType
	FlowVersion      string
	Status           string               // running, succeeded, failed, cancelled
	Steps            []StepResult         // 各步骤执行结果
	Output           datatype.JSONMap     // 最终输出
	ArchiveDrafts    []CandidateWrite     // 归档草稿候选
	MemoryCandidates []CandidateWrite     // 记忆候选
	Summaries        []CandidateWrite     // 摘要候选
	ModelCalls       []ModelCallSnapshot  // 模型调用快照
	StartedAt        time.Time
	FinishedAt       time.Time
	Error            string               // 错误信息
}

// StepResult 步骤执行结果
type StepResult struct {
	StepName   string
	Status     string    // pending, running, succeeded, failed, skipped
	Input      datatype.JSONMap
	Output     datatype.JSONMap
	StartedAt  time.Time
	FinishedAt time.Time
	Error      string
	LatencyMS  int64
}

// CandidateWrite 候选写入
type CandidateWrite struct {
	Kind        string           // metric_record, medication, allergy, condition, memory
	Title       string           // 显示标题
	Data        datatype.JSONMap // 数据内容
	Confidence  float64          // 置信度
	NeedConfirm bool             // 是否需要用户确认
	SourceStep  string           // 来源步骤
}

// ModelCallSnapshot 模型调用快照
type ModelCallSnapshot struct {
	TaskType         string
	Provider         string
	Model            string
	PromptVersion    string
	InputSnapshot    datatype.JSONMap
	OutputSnapshot   datatype.JSONMap
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
	LatencyMS        int64
	Status           string
	Error            string
}

// Engine 流程执行引擎接口
type Engine interface {
	Execute(ctx context.Context, flow *Flow, req FlowRequest) (*FlowResult, error)
}

// Registry 流程注册表
type Registry interface {
	Get(flowType FlowType) (*Flow, bool)
	List() []*Flow
	Register(flow *Flow)
}

// StepExecutor 步骤执行器接口
type StepExecutor interface {
	Execute(ctx context.Context, step FlowStep, input datatype.JSONMap, context StepContext) (datatype.JSONMap, error)
}

// StepContext 步骤上下文
type StepContext struct {
	FlowReq     FlowRequest
	StepResults map[string]StepResult
	ModelCaller ModelCaller
}

// ModelCaller 模型调用接口
type ModelCaller interface {
	Call(ctx context.Context, taskType string, input datatype.JSONMap) (ModelCallResult, error)
}

// ModelCallResult 模型调用结果
type ModelCallResult struct {
	Output       datatype.JSONMap
	RawResponse  string
	TokensUsed   int
	LatencyMS    int64
	Error        error
}

// ToolCallResult 工具调用结果
type ToolCallResult struct {
	ToolName   string
	Arguments  datatype.JSONMap
	Result     datatype.JSONMap
	Summary    string
	LatencyMS  int64
	Error      error
}

// IsSucceeded 是否成功完成
func (r *FlowResult) IsSucceeded() bool {
	return r.Status == "succeeded"
}

// IsFailed 是否失败
func (r *FlowResult) IsFailed() bool {
	return r.Status == "failed"
}

// GetStepResult 获取指定步骤的结果
func (r *FlowResult) GetStepResult(stepName string) *StepResult {
	for _, s := range r.Steps {
		if s.StepName == stepName {
			return &s
		}
	}
	return nil
}

// GetOutputValue 从输出中获取值
func (r *FlowResult) GetOutputValue(key string) (interface{}, bool) {
	val, ok := r.Output[key]
	return val, ok
}

// DefaultContextPolicy 返回默认上下文策略
func DefaultContextPolicy() ContextPolicy {
	return ContextPolicy{
		UseStructuredFacts: true,
		UseHealthMemory:    true,
		UsePersonalRAG:     false,
		UsePublicKnowledge: true,
		RecentMessageLimit: 10,
	}
}

// EmptyRetryPolicy 空重试策略
func EmptyRetryPolicy() RetryPolicy {
	return RetryPolicy{
		MaxRetries:  0,
		RetryDelay:  0,
		BackoffType: "fixed",
	}
}
