package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/zhimma/grove/app/api/service"
	"github.com/zhimma/grove/internal/provider"
	"github.com/zhimma/grove/pkg/reqctx"
	"github.com/zhimma/grove/pkg/response"
	"github.com/zhimma/grove/pkg/validation"
)

type AuthHandler struct {
	authSvc *service.AuthService
}

type IssueAccessTokenRequest struct {
	UserID string `json:"user_id" binding:"required" label:"用户ID"`
}

type IssueAccessTokenResponse struct {
	UserID      string `json:"user_id"`
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
}

type PhoneLoginRequest struct {
	Phone string `json:"phone" binding:"required" label:"手机号"`
	Code  string `json:"code" binding:"required" label:"验证码"`
}

type SMSCodeRequest struct {
	Phone string `json:"phone" binding:"required" label:"手机号"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required" label:"刷新令牌"`
}

type TokenPairResponse struct {
	UserID       string      `json:"user_id"`
	Phone        string      `json:"phone,omitempty"`
	Token        string      `json:"token"`
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	ExpiresIn    int64       `json:"expires_in"`
	TokenType    string      `json:"token_type"`
	User         *MeResponse `json:"user,omitempty"`
}

type MeResponse struct {
	UserID    string `json:"user_id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
}

func RegisterAuthRoutes(public *gin.RouterGroup, protected *gin.RouterGroup, p *provider.Provider) {
	h := &AuthHandler{
		authSvc: service.NewAuthService(p.TokenManager, defaultDB(p)),
	}
	public.POST("/auth/access-token", h.IssueAccessToken)
	public.POST("/auth/sms-code", h.SendSMSCode)
	public.POST("/auth/login", h.PhoneLogin)
	public.POST("/auth/phone-login", h.PhoneLogin)
	public.POST("/auth/refresh", h.RefreshToken)
	protected.GET("/me", h.Me)
}

func (h *AuthHandler) IssueAccessToken(c *gin.Context) {
	var req IssueAccessTokenRequest
	if c.Request.ContentLength > 0 {
		if err := validation.BindJSON(c, &req); err != nil {
			response.Fail(c, err)
			return
		}
	}

	out, err := h.authSvc.IssueAccessToken(c.Request.Context(), service.IssueAccessTokenInput{
		UserID: req.UserID,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}

	response.Success(c, IssueAccessTokenResponse{
		UserID:      out.UserID,
		AccessToken: out.AccessToken,
		TokenType:   out.TokenType,
	})
}

func (h *AuthHandler) SendSMSCode(c *gin.Context) {
	var req SMSCodeRequest
	if err := validation.BindJSON(c, &req); err != nil {
		response.Fail(c, err)
		return
	}
	if err := h.authSvc.SendSMSCode(c.Request.Context(), service.SendSMSCodeInput{Phone: req.Phone}); err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, gin.H{"ok": true})
}

func (h *AuthHandler) PhoneLogin(c *gin.Context) {
	var req PhoneLoginRequest
	if err := validation.BindJSON(c, &req); err != nil {
		response.Fail(c, err)
		return
	}

	out, err := h.authSvc.PhoneLogin(c.Request.Context(), service.PhoneLoginInput{
		Phone: req.Phone,
		Code:  req.Code,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, TokenPairResponse{
		UserID:       out.UserID,
		Phone:        out.Phone,
		Token:        out.AccessToken,
		AccessToken:  out.AccessToken,
		RefreshToken: out.RefreshToken,
		ExpiresIn:    out.ExpiresIn,
		TokenType:    out.TokenType,
		User: &MeResponse{
			UserID:   out.UserID,
			Phone:    out.Phone,
			Nickname: out.Phone,
		},
	})
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req RefreshTokenRequest
	if err := validation.BindJSON(c, &req); err != nil {
		response.Fail(c, err)
		return
	}

	out, err := h.authSvc.RefreshToken(c.Request.Context(), service.RefreshTokenInput{
		RefreshToken: req.RefreshToken,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, TokenPairResponse{
		UserID:       out.UserID,
		Token:        out.AccessToken,
		AccessToken:  out.AccessToken,
		RefreshToken: out.RefreshToken,
		ExpiresIn:    out.ExpiresIn,
		TokenType:    out.TokenType,
	})
}

func (h *AuthHandler) Me(c *gin.Context) {
	out, err := h.authSvc.Me(c.Request.Context(), service.MeInput{
		UserID: reqctx.GetUserID(c),
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, MeResponse{
		UserID:    out.UserID,
		Name:      out.Name,
		Email:     out.Email,
		Phone:     out.Phone,
		Nickname:  out.Nickname,
		AvatarURL: out.AvatarURL,
	})
}
