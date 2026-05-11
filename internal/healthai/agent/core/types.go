package core

import (
	"context"
	"encoding/json"
	"time"
)

// Agent 是 ReAct Agent 的核心结构
type Agent struct {
	Planner      Planner
	Executor     Executor
	ToolRegistry *ToolRegistry
	Memory       MemoryManager
	MaxSteps     int
}

// NewAgent 创建一个新的 Agent 实例
func NewAgent(planner Planner, executor Executor, registry *ToolRegistry) *Agent {
	return &Agent{
		Planner:      planner,
		Executor:     executor,
		ToolRegistry: registry,
		MaxSteps:     5,
	}
}

// Run 执行 Agent 对话
func (a *Agent) Run(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	return a.Executor.Execute(ctx, req, a.ToolRegistry, a.MaxSteps)
}

// ChatRequest 用户对话请求
type ChatRequest struct {
	TraceID        string
	UserID         string
	FamilyMemberID string
	Message        string
	SessionID      string
}

// ChatResponse Agent 对话响应
type ChatResponse struct {
	TraceID          string
	Intent           string
	Answer           string
	Steps            []ReActStep
	ToolCalls        []ToolCall
	SuggestedActions []SuggestedAction
	Evidence         []Evidence
	LatencyMS        int64
}

// ReActStep ReAct 循环中的单步
type ReActStep struct {
	StepNumber  int               `json:"step_number"`
	Thought     string            `json:"thought"`     // LLM 思考过程
	Action      Action            `json:"action"`      // 选择的行动
	Observation string            `json:"observation"` // 工具执行结果
	IsFinal     bool              `json:"is_final"`    // 是否是最终答案
	Answer      string            `json:"answer"`      // 最终答案（如果是 final step）
	Timestamp   time.Time         `json:"timestamp"`
}

// Action 表示要执行的行动
type Action struct {
	ToolName  string                 `json:"tool_name"`
	Arguments map[string]interface{} `json:"arguments"`
}

// ToolCall 工具调用记录
type ToolCall struct {
	StepNumber int                    `json:"step_number"`
	ToolName   string                 `json:"tool_name"`
	Arguments  map[string]interface{}   `json:"arguments"`
	Result     ToolResult             `json:"result"`
	LatencyMS  int64                  `json:"latency_ms"`
	Error      string                 `json:"error,omitempty"`
}

// ToolResult 工具执行结果
type ToolResult struct {
	Data    map[string]interface{} `json:"data"`
	Summary string                 `json:"summary"` // 用于 Observation 的简短描述
}

// SuggestedAction 建议的下一步行动
type SuggestedAction struct {
	Type    string                 `json:"type"`
	Label   string                 `json:"label"`
	Payload map[string]interface{} `json:"payload,omitempty"`
}

// Evidence 证据/数据源
type Evidence struct {
	Type  string                 `json:"type"`
	ID    string                 `json:"id,omitempty"`
	Title string                 `json:"title,omitempty"`
	Data  map[string]interface{} `json:"data,omitempty"`
}

// Planner 规划器接口
type Planner interface {
	// PlanNextStep 规划下一步行动
	PlanNextStep(ctx context.Context, req ChatRequest, previousSteps []ReActStep, tools []Tool) (ReActStep, error)
}

// Executor 执行器接口
type Executor interface {
	// Execute 执行 ReAct 循环
	Execute(ctx context.Context, req ChatRequest, registry *ToolRegistry, maxSteps int) (ChatResponse, error)
}

// Tool 工具接口
type Tool interface {
	Name() string
	Description() string
	Schema() ToolSchema
	Execute(ctx context.Context, args map[string]interface{}) (ToolResult, error)
}

// ToolSchema 工具参数模式（JSON Schema 简化版）
type ToolSchema struct {
	Type        string              `json:"type"`
	Description string              `json:"description,omitempty"`
	Properties  map[string]Property `json:"properties,omitempty"`
	Required    []string            `json:"required,omitempty"`
}

// Property 工具参数属性
type Property struct {
	Type        string    `json:"type"`
	Description string    `json:"description,omitempty"`
	Enum        []string  `json:"enum,omitempty"`
	Items       *Property `json:"items,omitempty"`
}

// ToolRegistry 工具注册表
type ToolRegistry struct {
	tools map[string]Tool
}

// NewToolRegistry 创建新的工具注册表
func NewToolRegistry() *ToolRegistry {
	return &ToolRegistry{
		tools: make(map[string]Tool),
	}
}

// Register 注册工具
func (r *ToolRegistry) Register(tool Tool) {
	r.tools[tool.Name()] = tool
}

// Get 获取工具
func (r *ToolRegistry) Get(name string) (Tool, bool) {
	tool, ok := r.tools[name]
	return tool, ok
}

// List 列出所有工具
func (r *ToolRegistry) List() []Tool {
	tools := make([]Tool, 0, len(r.tools))
	for _, tool := range r.tools {
		tools = append(tools, tool)
	}
	return tools
}

// ToPromptFormat 生成工具描述用于 LLM Prompt
func (r *ToolRegistry) ToPromptFormat() string {
	var result string
	for _, tool := range r.List() {
		result += formatToolForPrompt(tool) + "\n\n"
	}
	return result
}

// formatToolForPrompt 格式化单个工具描述
func formatToolForPrompt(tool Tool) string {
	schema := tool.Schema()

	desc := tool.Name() + ": " + tool.Description()

	if len(schema.Properties) > 0 {
		desc += "\n参数："
		for name, prop := range schema.Properties {
			desc += "\n  - " + name + " (" + prop.Type + "): " + prop.Description
			for _, req := range schema.Required {
				if req == name {
					desc += " [必需]"
					break
				}
			}
		}
	}

	return desc
}

// MemoryManager 内存管理器接口
type MemoryManager interface {
	// Load 加载用户相关记忆
	Load(ctx context.Context, userID string) (Memory, error)

	// Save 保存新的记忆
	Save(ctx context.Context, userID string, memory MemoryItem) error
}

// Memory 用户记忆集合
type Memory struct {
	UserID      string       `json:"user_id"`
	Items       []MemoryItem `json:"items"`
	Preferences Preferences  `json:"preferences"`
}

// MemoryItem 单个记忆项
type MemoryItem struct {
	Type       string    `json:"type"`
	Content    string    `json:"content"`
	Confidence float64   `json:"confidence"`
	CreatedAt  time.Time `json:"created_at"`
}

// Preferences 用户偏好
type Preferences struct {
	CommunicationStyle string   `json:"communication_style"` // formal, casual, detailed, concise
	ReminderFrequency  string   `json:"reminder_frequency"`  // daily, weekly, monthly
	TopicsOfInterest   []string `json:"topics_of_interest"`
}

// PlanningRequest 规划请求
type PlanningRequest struct {
	UserMessage    string
	UserID         string
	FamilyMemberID string
	PreviousSteps  []ReActStep
	AvailableTools []Tool
	Context        Memory
}

// ExecutionRequest 执行请求
type ExecutionRequest struct {
	Plan     Plan
	Tools    *ToolRegistry
	MaxSteps int
}

// Plan 执行计划
type Plan struct {
	Intent  string
	Steps   []PlanStep
	Context map[string]interface{}
}

// PlanStep 计划中的单步
type PlanStep struct {
	Number      int
	ToolName    string
	Arguments   map[string]interface{}
	Description string
}

// PlanningResponse 规划响应
type PlanningResponse struct {
	Step ReActStep
}

// JSON 序列化辅助方法
func (s ReActStep) ToJSON() (string, error) {
	data, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (s ReActStep) FromJSON(jsonStr string) error {
	return json.Unmarshal([]byte(jsonStr), &s)
}
