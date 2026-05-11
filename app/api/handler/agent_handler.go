package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/zhimma/grove/app/api/service"
	"github.com/zhimma/grove/internal/provider"
	"github.com/zhimma/grove/pkg/reqctx"
	"github.com/zhimma/grove/pkg/response"
	"github.com/zhimma/grove/pkg/validation"
)

type AgentHandler struct {
	svc *service.Service
}

type agentChatRequest struct {
	SessionID      string `json:"session_id" label:"会话ID"`
	FamilyMemberID string `json:"family_member_id" label:"家庭成员ID"`
	Message        string `json:"message" binding:"required" label:"消息内容"`
}

func RegisterAgentRoutes(protected *gin.RouterGroup, p *provider.Provider) {
	h := &AgentHandler{
		svc: service.NewService(defaultDB(p), p.ModelGateway),
	}

	protected.POST("/agent/chat", h.Chat)
	protected.GET("/agent/sessions", h.ListSessions)
	protected.GET("/agent/sessions/:id/messages", h.ListMessages)
	protected.GET("/agent/runs/:id", h.GetRun)
}

func (h *AgentHandler) Chat(c *gin.Context) {
	var req agentChatRequest
	if err := validation.BindJSON(c, &req); err != nil {
		response.Fail(c, err)
		return
	}
	out, err := h.svc.Chat(c.Request.Context(), service.ChatInput{
		UserID:         reqctx.GetUserID(c),
		SessionID:      req.SessionID,
		FamilyMemberID: req.FamilyMemberID,
		Message:        req.Message,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, out)
}

func (h *AgentHandler) ListSessions(c *gin.Context) {
	items, err := h.svc.ListSessions(c.Request.Context(), reqctx.GetUserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, gin.H{"list": items})
}

func (h *AgentHandler) ListMessages(c *gin.Context) {
	items, err := h.svc.ListMessages(c.Request.Context(), reqctx.GetUserID(c), c.Param("id"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, gin.H{"list": items})
}

func (h *AgentHandler) GetRun(c *gin.Context) {
	run, err := h.svc.GetRun(c.Request.Context(), reqctx.GetUserID(c), c.Param("id"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, run)
}
