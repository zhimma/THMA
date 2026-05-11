package planner

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/zhimma/grove/internal/healthai/agent/core"
	"github.com/zhimma/grove/internal/healthai/modelgateway"
)

// LLMPlanner 使用 LLM 进行规划
type LLMPlanner struct {
	gateway modelgateway.Gateway
}

// NewLLMPlanner 创建新的 LLM 规划器
func NewLLMPlanner(gateway modelgateway.Gateway) *LLMPlanner {
	return &LLMPlanner{
		gateway: gateway,
	}
}

// PlanNextStep 规划下一步行动
func (p *LLMPlanner) PlanNextStep(
	ctx context.Context,
	req core.ChatRequest,
	previousSteps []core.ReActStep,
	tools []core.Tool,
) (core.ReActStep, error) {
	// 构建工具描述
	toolsDesc := buildToolsDescription(tools)

	// 构建上下文（历史步骤）
	context := buildStepContext(previousSteps)

	// 构建 Prompt
	prompt := buildPlanningPrompt(req.Message, toolsDesc, context)

	// 调用 LLM
	resp, err := p.gateway.GenerateText(ctx, modelgateway.TextRequest{
		TraceID:       req.TraceID,
		TaskType:      "agent_planning",
		Prompt:        prompt,
		PromptVersion: "1.0",
	})
	if err != nil {
		return core.ReActStep{}, fmt.Errorf("failed to get plan from LLM: %w", err)
	}

	// 解析响应
	return p.parsePlanningResponse(resp.Text, len(previousSteps)+1)
}

// buildToolsDescription 构建工具描述
func buildToolsDescription(tools []core.Tool) string {
	if len(tools) == 0 {
		return "无可用工具"
	}

	var desc strings.Builder
	desc.WriteString("可用工具：\n")

	for i, tool := range tools {
		desc.WriteString(fmt.Sprintf("\n%d. %s\n", i+1, tool.Name()))
		desc.WriteString(fmt.Sprintf("   描述：%s\n", tool.Description()))

		schema := tool.Schema()
		if len(schema.Properties) > 0 {
			desc.WriteString("   参数：\n")
			for name, prop := range schema.Properties {
				desc.WriteString(fmt.Sprintf("     - %s (%s): %s", name, prop.Type, prop.Description))
				if isRequired(schema.Required, name) {
					desc.WriteString(" [必需]")
				}
				desc.WriteString("\n")
			}
		}
	}

	return desc.String()
}

// buildStepContext 构建历史步骤上下文
func buildStepContext(steps []core.ReActStep) string {
	if len(steps) == 0 {
		return "（新对话，无历史步骤）"
	}

	var context strings.Builder
	context.WriteString("历史步骤：\n")

	for _, step := range steps {
		context.WriteString(fmt.Sprintf("\n步骤 %d:\n", step.StepNumber))
		context.WriteString(fmt.Sprintf("  思考：%s\n", step.Thought))
		if step.Action.ToolName != "" {
			context.WriteString(fmt.Sprintf("  行动：调用 %s\n", step.Action.ToolName))
			if len(step.Action.Arguments) > 0 {
				args, _ := json.Marshal(step.Action.Arguments)
				context.WriteString(fmt.Sprintf("  参数：%s\n", string(args)))
			}
		}
		if step.Observation != "" {
			context.WriteString(fmt.Sprintf("  观察：%s\n", step.Observation))
		}
	}

	return context.String()
}

// buildPlanningPrompt 构建规划 Prompt
func buildPlanningPrompt(userMessage, toolsDesc, context string) string {
	return fmt.Sprintf(`你是一个智能健康管理 Agent 的规划器。你的任务是分析用户消息，决定下一步行动。

%s

%s

当前用户消息："%s"

请分析并决定下一步行动。你的输出必须是一个 JSON 对象，格式如下：

{
  "thought": "你的思考过程，包括：1）用户想要什么；2）需要什么信息；3）下一步应该做什么",
  "action": "工具名称或 'final_answer'",
  "arguments": {
    "参数名": "参数值"
  },
  "is_final": false,
  "answer": "如果是最终答案，写在这里（当 is_final 为 true 时必填）"
}

规则：
1. 如果需要查询数据（如趋势、档案），使用对应的查询工具
2. 如果需要记录数据，使用记录工具
3. 如果可以直接回答用户（如问候、简单问题），设置 is_final 为 true 并给出 answer
4. 如果工具调用失败，尝试调整参数重试，或给出友好的错误信息
5. 参数必须是工具所需的类型

只输出 JSON，不要输出其他内容。`, toolsDesc, context, userMessage)
}

// parsePlanningResponse 解析规划响应
func (p *LLMPlanner) parsePlanningResponse(text string, stepNumber int) (core.ReActStep, error) {
	// 清理文本（移除 markdown 代码块等）
	text = cleanJSONResponse(text)

	var resp PlanningResponse
	if err := json.Unmarshal([]byte(text), &resp); err != nil {
		// 尝试从文本中提取 JSON
		jsonStr := extractJSON(text)
		if jsonStr == "" {
			return fallbackToDirectAnswer(text, stepNumber), nil
		}
		if err := json.Unmarshal([]byte(jsonStr), &resp); err != nil {
			return fallbackToDirectAnswer(text, stepNumber), nil
		}
	}

	return core.ReActStep{
		StepNumber: stepNumber,
		Thought:    resp.Thought,
		Action: core.Action{
			ToolName:  resp.Action,
			Arguments: resp.Arguments,
		},
		IsFinal: resp.IsFinal,
		Answer:  resp.Answer,
	}, nil
}

// PlanningResponse LLM 规划响应结构
type PlanningResponse struct {
	Thought   string                 `json:"thought"`
	Action    string                 `json:"action"`
	Arguments map[string]interface{} `json:"arguments"`
	IsFinal   bool                   `json:"is_final"`
	Answer    string                 `json:"answer"`
}

// cleanJSONResponse 清理 JSON 响应
func cleanJSONResponse(text string) string {
	// 移除 markdown 代码块标记
	text = strings.TrimSpace(text)
	if strings.HasPrefix(text, "```json") {
		text = strings.TrimPrefix(text, "```json")
		text = strings.TrimSuffix(text, "```")
	} else if strings.HasPrefix(text, "```") {
		text = strings.TrimPrefix(text, "```")
		text = strings.TrimSuffix(text, "```")
	}
	return strings.TrimSpace(text)
}

// extractJSON 从文本中提取 JSON
func extractJSON(text string) string {
	// 查找 JSON 对象
	start := strings.Index(text, "{")
	if start == -1 {
		return ""
	}

	// 找匹配的 }
	depth := 0
	for i := start; i < len(text); i++ {
		switch text[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return text[start : i+1]
			}
		}
	}

	return ""
}

// fallbackToDirectAnswer 作为最终答案回退
func fallbackToDirectAnswer(text string, stepNumber int) core.ReActStep {
	return core.ReActStep{
		StepNumber: stepNumber,
		Thought:    "无法解析 LLM 响应，使用原始文本作为回答",
		Action:     core.Action{},
		IsFinal:    true,
		Answer:     text,
	}
}

// isRequired 检查参数是否是必需的
func isRequired(required []string, name string) bool {
	for _, r := range required {
		if r == name {
			return true
		}
	}
	return false
}
