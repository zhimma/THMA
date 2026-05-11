package service

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/zhimma/grove/internal/healthai/agent/core"
	"github.com/zhimma/grove/internal/healthai/agent/executor"
	"github.com/zhimma/grove/internal/healthai/agent/planner"
	"github.com/zhimma/grove/internal/healthai/agent/tools"
	"github.com/zhimma/grove/internal/healthai/agent/tools/archive"
	"github.com/zhimma/grove/internal/healthai/agent/tools/family"
	"github.com/zhimma/grove/internal/healthai/agent/tools/metric"
	"github.com/zhimma/grove/internal/healthai/agent/tools/rag"
	"github.com/zhimma/grove/internal/healthai/agent/tools/reminder"
	"github.com/zhimma/grove/internal/healthai/agent/tools/risk"
	"github.com/zhimma/grove/internal/healthai/modelgateway"
	"github.com/zhimma/grove/internal/model"
	pkgerrors "github.com/zhimma/grove/pkg/errors"
)

const (
	agentSessionActive = "active"
	agentRunSucceeded  = "succeeded"
	agentRunFailed     = "failed"
)

// Service Agent 服务
type Service struct {
	db       *gorm.DB
	agent    *core.Agent
	registry *tools.Registry
}

// ChatInput Agent 对话输入
type ChatInput struct {
	UserID         string
	SessionID      string
	FamilyMemberID string
	Message        string
}

// ChatOutput Agent 对话输出
type ChatOutput struct {
	SessionID        string                `json:"session_id"`
	RunID            string                `json:"run_id"`
	Intent           string                `json:"intent"`
	Answer           string                `json:"answer"`
	Steps            []core.ReActStep      `json:"steps"`
	ToolCalls        []core.ToolCall       `json:"tool_calls"`
	SuggestedActions []core.SuggestedAction `json:"suggested_actions,omitempty"`
	Evidence         []core.Evidence       `json:"evidence,omitempty"`
}

// NewService 创建新的 Agent 服务
func NewService(db *gorm.DB, gateway modelgateway.Gateway) *Service {
	// 如果 gateway 为 nil，使用规则规划器
	var plannerImpl core.Planner
	if gateway != nil {
		plannerImpl = planner.NewLLMPlanner(gateway)
	} else {
		plannerImpl = &rulePlanner{db: db}
	}

	// 创建工具注册表
	registry := tools.NewRegistry()

	// 注册所有工具
	registry.Register(metric.NewTrendTool(db))
	registry.Register(metric.NewRecordTool(db))
	registry.Register(archive.NewDraftListTool(db))
	registry.Register(archive.NewConfirmTool(db))
	registry.Register(family.NewSwitchTool(db))
	registry.Register(family.NewListTool(db))
	registry.Register(risk.NewCheckTool(db))
	registry.Register(risk.NewExplainTool(db))
	registry.Register(reminder.NewListTool(db))
	registry.Register(reminder.NewCreateTool(db))
	registry.Register(reminder.NewCompleteTool(db))
	registry.Register(rag.NewQueryTool(&rag.MockRAGService{}))

	// 创建 ReAct Executor
	reactExecutor := executor.NewReActExecutor(plannerImpl)

	// 创建 Agent
	agent := core.NewAgent(
		plannerImpl,
		reactExecutor,
		registry.CoreRegistry(),
	)

	return &Service{
		db:       db,
		agent:    agent,
		registry: registry,
	}
}

// Chat 处理对话请求
func (s *Service) Chat(ctx context.Context, input ChatInput) (*ChatOutput, error) {
	if err := s.requireDBAndUser(input.UserID); err != nil {
		return nil, err
	}

	message := strings.TrimSpace(input.Message)
	if message == "" {
		return nil, pkgerrors.InvalidParams().WithMessage("消息内容不能为空")
	}

	// 解析或创建会话
	session, err := s.resolveSession(ctx, input)
	if err != nil {
		return nil, err
	}

	// 保存用户消息
	if err := s.saveUserMessage(ctx, session.ID, input.UserID, message); err != nil {
		return nil, err
	}

	// 创建 TraceID
	traceID := uuid.NewString()

	// 执行 Agent
	startTime := time.Now()
	resp, err := s.agent.Run(ctx, core.ChatRequest{
		TraceID:        traceID,
		UserID:         input.UserID,
		FamilyMemberID: session.FamilyMemberID,
		Message:        message,
		SessionID:      session.ID,
	})
	_ = time.Since(startTime) // 记录但不使用，避免未使用变量警告

	// 确定状态
	status := agentRunSucceeded
	if err != nil {
		status = agentRunFailed
	}

	// 保存运行记录
	run := &model.AgentRun{
		TraceID:         traceID,
		SessionID:       session.ID,
		UserID:          input.UserID,
		FamilyMemberID:  session.FamilyMemberID,
		Intent:          resp.Intent,
		Status:          status,
		InputSnapshot:   map[string]any{"message": message},
		ContextSnapshot: map[string]any{"steps": len(resp.Steps)},
		OutputSnapshot: map[string]any{
			"answer":    resp.Answer,
			"tool_calls": len(resp.ToolCalls),
		},
		StartedAt:  startTime,
		FinishedAt: &[]time.Time{time.Now()}[0],
	}

	if err := s.db.WithContext(ctx).Create(run).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}

	// 保存步骤
	if err := s.saveSteps(ctx, run.ID, resp.Steps); err != nil {
		return nil, err
	}

	// 保存工具调用
	if err := s.saveToolCalls(ctx, run.ID, resp.ToolCalls); err != nil {
		return nil, err
	}

	// 保存助手回复
	if err := s.saveAssistantMessage(ctx, session.ID, input.UserID, resp.Answer, run.ID); err != nil {
		return nil, err
	}

	return &ChatOutput{
		SessionID:        session.ID,
		RunID:            run.ID,
		Intent:           resp.Intent,
		Answer:           resp.Answer,
		Steps:            resp.Steps,
		ToolCalls:        resp.ToolCalls,
		SuggestedActions: resp.SuggestedActions,
		Evidence:         resp.Evidence,
	}, nil
}

// saveSteps 保存执行步骤
func (s *Service) saveSteps(ctx context.Context, runID string, steps []core.ReActStep) error {
	for _, step := range steps {
		stepRecord := &model.AgentStep{
			RunID:     runID,
			StepIndex: step.StepNumber,
			StepType:  s.getStepType(step),
			Status:    "succeeded",
			Input:     map[string]any{"thought": step.Thought, "action": step.Action.ToolName},
			Output:    map[string]any{"observation": step.Observation, "is_final": step.IsFinal},
		}

		if step.IsFinal {
			stepRecord.Output["answer"] = step.Answer
		}

		if err := s.db.WithContext(ctx).Create(stepRecord).Error; err != nil {
			return err
		}
	}
	return nil
}

// getStepType 获取步骤类型
func (s *Service) getStepType(step core.ReActStep) string {
	if step.IsFinal {
		return "final"
	}
	if step.Action.ToolName != "" {
		return "tool"
	}
	return "thought"
}

// saveToolCalls 保存工具调用
func (s *Service) saveToolCalls(ctx context.Context, runID string, calls []core.ToolCall) error {
	for _, call := range calls {
		toolRecord := &model.AgentToolCall{
			RunID:     runID,
			ToolName:  call.ToolName,
			Arguments: call.Arguments,
			Result:    call.Result.Data,
			LatencyMS: call.LatencyMS,
			Error:     call.Error,
		}

		if err := s.db.WithContext(ctx).Create(toolRecord).Error; err != nil {
			return err
		}
	}
	return nil
}

// resolveSession 解析或创建会话
func (s *Service) resolveSession(ctx context.Context, input ChatInput) (*model.AgentSession, error) {
	sessionID := strings.TrimSpace(input.SessionID)
	if sessionID != "" {
		session, err := s.getSession(ctx, input.UserID, sessionID)
		if err != nil {
			return nil, err
		}
		return session, nil
	}

	session := model.AgentSession{
		UserID:         input.UserID,
		FamilyMemberID: strings.TrimSpace(input.FamilyMemberID),
		Title:          buildSessionTitle(input.Message),
		Status:         agentSessionActive,
	}

	if err := s.db.WithContext(ctx).Create(&session).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}

	return &session, nil
}

// getSession 获取会话
func (s *Service) getSession(ctx context.Context, userID, sessionID string) (*model.AgentSession, error) {
	var session model.AgentSession
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND id = ?", userID, strings.TrimSpace(sessionID)).
		First(&session).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, pkgerrors.NotFound().WithMessage("会话不存在")
		}
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return &session, nil
}

// saveUserMessage 保存用户消息
func (s *Service) saveUserMessage(ctx context.Context, sessionID, userID, content string) error {
	message := model.AgentMessage{
		SessionID:   sessionID,
		UserID:      userID,
		Role:        "user",
		Content:     content,
		ContentType: "text",
		Metadata:    map[string]any{},
	}
	return s.db.WithContext(ctx).Create(&message).Error
}

// saveAssistantMessage 保存助手消息
func (s *Service) saveAssistantMessage(ctx context.Context, sessionID, userID, content, runID string) error {
	message := model.AgentMessage{
		SessionID:   sessionID,
		UserID:      userID,
		Role:        "assistant",
		Content:     content,
		ContentType: "text",
		Metadata: map[string]any{
			"run_id": runID,
		},
	}
	return s.db.WithContext(ctx).Create(&message).Error
}

// ListSessions 列出用户会话
func (s *Service) ListSessions(ctx context.Context, userID string) ([]model.AgentSession, error) {
	if err := s.requireDBAndUser(userID); err != nil {
		return nil, err
	}

	var sessions []model.AgentSession
	if err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("updated_at DESC").
		Find(&sessions).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return sessions, nil
}

// ListMessages 列出会话消息
func (s *Service) ListMessages(ctx context.Context, userID, sessionID string) ([]model.AgentMessage, error) {
	if err := s.requireDBAndUser(userID); err != nil {
		return nil, err
	}

	if _, err := s.getSession(ctx, userID, sessionID); err != nil {
		return nil, err
	}

	var messages []model.AgentMessage
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND session_id = ?", userID, sessionID).
		Order("created_at ASC").
		Find(&messages).Error; err != nil {
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return messages, nil
}

// GetRun 获取运行记录
func (s *Service) GetRun(ctx context.Context, userID, runID string) (*model.AgentRun, error) {
	if err := s.requireDBAndUser(userID); err != nil {
		return nil, err
	}

	var run model.AgentRun
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND id = ?", userID, strings.TrimSpace(runID)).
		First(&run).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, pkgerrors.NotFound().WithMessage("运行记录不存在")
		}
		return nil, pkgerrors.Internal().WithCause(err)
	}
	return &run, nil
}

// requireDBAndUser 验证数据库和用户
func (s *Service) requireDBAndUser(userID string) error {
	if s == nil || s.db == nil {
		return pkgerrors.ServiceUnavailable().WithMessage("Agent服务未配置")
	}
	if strings.TrimSpace(userID) == "" {
		return pkgerrors.Unauthorized().WithMessage("缺少用户身份信息")
	}
	return nil
}

// buildSessionTitle 构建会话标题
func buildSessionTitle(message string) string {
	title := strings.TrimSpace(message)
	if title == "" {
		return "健康对话"
	}
	runes := []rune(title)
	if len(runes) > 30 {
		return string(runes[:30])
	}
	return title
}

// rulePlanner 规则规划器（当 LLM 不可用时使用）
type rulePlanner struct {
	db *gorm.DB
}

// PlanNextStep 基于规则规划下一步
func (p *rulePlanner) PlanNextStep(ctx context.Context, req core.ChatRequest, previousSteps []core.ReActStep, tools []core.Tool) (core.ReActStep, error) {
	stepNum := len(previousSteps) + 1
	message := req.Message

	// 如果已经有步骤，直接返回最终结果
	if len(previousSteps) > 0 {
		lastStep := previousSteps[len(previousSteps)-1]
		if lastStep.Action.ToolName != "" {
			// 上一步执行了工具，现在给出最终回答
			return core.ReActStep{
				StepNumber: stepNum,
				Thought:    "已获取所需信息，可以给出回答",
				Action:     core.Action{},
				IsFinal:    true,
				Answer:     fmt.Sprintf("根据查询结果：%s", lastStep.Observation),
			}, nil
		}
	}

	// 规则匹配
	if containsAny(message, "记录", "录入", "填") && detectMetricCode(message) != "" {
		return core.ReActStep{
			StepNumber: stepNum,
			Thought:    "用户想记录健康数据",
			Action: core.Action{
				ToolName:  "health_metric_record",
				Arguments: map[string]any{"metric_code": detectMetricCode(message), "metric_name": detectMetricName(message), "value": extractValue(message)},
			},
		}, nil
	}

	if containsAny(message, "趋势", "最近", "变化", "怎么样") && detectMetricCode(message) != "" {
		return core.ReActStep{
			StepNumber: stepNum,
			Thought:    "用户想查询指标趋势，需要调用 metric_trend 工具",
			Action: core.Action{
				ToolName:  "metric_trend",
				Arguments: map[string]any{"metric_code": detectMetricCode(message), "time_range": "30d"},
			},
		}, nil
	}

	if containsAny(message, "待确认", "归档", "草稿") {
		return core.ReActStep{
			StepNumber: stepNum,
			Thought:    "用户想查看待确认归档",
			Action: core.Action{
				ToolName:  "archive_draft_list",
				Arguments: map[string]any{"limit": 10},
			},
		}, nil
	}

	if containsAny(message, "风险", "异常", "预警") {
		return core.ReActStep{
			StepNumber: stepNum,
			Thought:    "用户想检查风险预警",
			Action: core.Action{
				ToolName:  "risk_check",
				Arguments: map[string]any{},
			},
		}, nil
	}

	if containsAny(message, "提醒", "复查") {
		return core.ReActStep{
			StepNumber: stepNum,
			Thought:    "用户想管理提醒",
			Action: core.Action{
				ToolName:  "reminder_list",
				Arguments: map[string]any{},
			},
		}, nil
	}

	if containsAny(message, "切换", "换成") && containsAny(message, "家人", "成员", "爸爸", "妈妈") {
		return core.ReActStep{
			StepNumber: stepNum,
			Thought:    "用户想切换家庭成员",
			Action: core.Action{
				ToolName:  "family_switch",
				Arguments: map[string]any{"member_name": extractFamilyMemberName(message)},
			},
		}, nil
	}

	// 默认：直接回答
	return core.ReActStep{
		StepNumber: stepNum,
		Thought:    "用户询问一般性问题，直接回答",
		Action:     core.Action{},
		IsFinal:    true,
		Answer:     "您好！我是您的健康管理助手。我可以帮您：\n1. 查询健康指标趋势\n2. 查看待确认归档\n3. 检查风险预警\n4. 管理提醒\n\n请问有什么可以帮您的？",
	}, nil
}

func containsAny(text string, words ...string) bool {
	for _, word := range words {
		if strings.Contains(text, word) {
			return true
		}
	}
	return false
}

func detectMetricCode(message string) string {
	message = strings.ToLower(message)
	switch {
	case strings.Contains(message, "尿酸") || strings.Contains(message, "uric"):
		return "uric_acid"
	case strings.Contains(message, "血压") || strings.Contains(message, "blood pressure"):
		return "blood_pressure"
	case strings.Contains(message, "血糖") || strings.Contains(message, "glucose"):
		return "fasting_glucose"
	case strings.Contains(message, "体重") || strings.Contains(message, "weight"):
		return "weight"
	case strings.Contains(message, "心率") || strings.Contains(message, "heart rate"):
		return "heart_rate"
	default:
		return "unknown"
	}
}

func extractFamilyMemberName(message string) string {
	members := []string{"爸爸", "妈妈", "爷爷", "奶奶", "配偶", "老公", "老婆", "孩子", "儿子", "女儿"}
	for _, member := range members {
		if strings.Contains(message, member) {
			return member
		}
	}
	return ""
}

func detectMetricName(message string) string {
	switch detectMetricCode(message) {
	case "uric_acid":
		return "尿酸"
	case "blood_pressure":
		return "血压"
	case "fasting_glucose":
		return "血糖"
	case "weight":
		return "体重"
	case "heart_rate":
		return "心率"
	default:
		return ""
	}
}

func extractValue(message string) float64 {
	// 简单的数字提取
	re := regexp.MustCompile(`(\d+(?:\.\d+)?)`)
	matches := re.FindStringSubmatch(message)
	if len(matches) > 1 {
		val, _ := strconv.ParseFloat(matches[1], 64)
		return val
	}
	return 0
}
