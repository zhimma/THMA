package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.temporal.io/sdk/client"
	"gorm.io/gorm"

	"github.com/zhimma/grove/app/api/service/health"
	"github.com/zhimma/grove/internal/datatype"
	"github.com/zhimma/grove/internal/healthai/temporalworker"
	"github.com/zhimma/grove/internal/provider"
	"github.com/zhimma/grove/pkg/errors"
	"github.com/zhimma/grove/pkg/reqctx"
	"github.com/zhimma/grove/pkg/response"
	"github.com/zhimma/grove/pkg/validation"
)

// HealthHandler 健康管理 Handler（使用拆分后的服务）
type HealthHandler struct {
	familySvc    *health.FamilyService
	materialSvc  *health.MaterialService
	archiveSvc   *health.ArchiveService
	recordSvc    *health.RecordService
	riskSvc      *health.RiskService
	reminderSvc  *health.ReminderService
	temporalClient client.Client
	temporalQueue  string
}

// RegisterHealthRoutes 注册健康相关路由
func RegisterHealthRoutes(protected *gin.RouterGroup, p *provider.Provider) {
	db := getHealthDB(p)
	storage := p.Storage

	// 创建拆分后的服务
	familySvc := health.NewFamilyService(db)
	materialSvc := health.NewMaterialService(db, storage, nil) // TODO: 配置 MaterialFlow
	archiveSvc := health.NewArchiveService(db)
	recordSvc := health.NewRecordService(db)
	riskSvc := health.NewRiskService(db)
	reminderSvc := health.NewReminderService(db)

	h := &HealthHandler{
		familySvc:    familySvc,
		materialSvc:  materialSvc,
		archiveSvc:   archiveSvc,
		recordSvc:    recordSvc,
		riskSvc:      riskSvc,
		reminderSvc:  reminderSvc,
		temporalClient: temporalClient(p),
		temporalQueue:  temporalTaskQueue(p),
	}

	// 家庭成员路由
	protected.GET("/family-members", h.ListFamilyMembers)
	protected.POST("/family-members", h.CreateFamilyMember)
	protected.PUT("/family-members/:id", h.UpdateFamilyMember)
	protected.DELETE("/family-members/:id", h.DeleteFamilyMember)

	// 材料路由
	protected.POST("/health/materials/text", h.CreateTextMaterial)
	protected.POST("/health/materials/upload", h.UploadMaterial)
	protected.GET("/health/materials", h.ListMaterials)
	protected.GET("/health/materials/:id", h.GetMaterial)
	protected.GET("/health/materials/:id/parse-status", h.ParseStatus)
	protected.POST("/health/materials/:id/reparse", h.ReparseMaterial)
	// 兼容路径
	protected.POST("/materials/upload", h.UploadMaterial)
	protected.POST("/health-inputs", h.CreateTextMaterial)
	protected.GET("/materials", h.ListMaterials)
	protected.GET("/materials/:id", h.GetMaterial)
	protected.GET("/materials/:id/parse-status", h.ParseStatus)
	protected.POST("/materials/:id/reparse", h.ReparseMaterial)

	// 归档草稿路由
	protected.GET("/archive-drafts", h.ListDrafts)
	protected.POST("/archive-drafts/:id/confirm", h.ConfirmDraft)
	protected.POST("/archive-drafts/:id/edit-confirm", h.EditConfirmDraft)
	protected.POST("/archive-drafts/:id/ignore", h.IgnoreDraft)

	// 健康档案路由
	protected.GET("/health/records", h.ListRecords)
	protected.GET("/health/timeline", h.ListTimeline)
	protected.GET("/health/trends/:metric", h.MetricTrend)
	protected.GET("/health/risks", h.ListRisks)
	protected.GET("/health/dashboard", h.Dashboard)
	// 兼容路径
	protected.GET("/health-records", h.ListRecords)
	protected.POST("/health-records", h.CreateHealthRecord)
	protected.GET("/health-records/:id", h.GetRecord)
	protected.GET("/health-timeline", h.ListTimeline)
	protected.GET("/metrics/:metric_code/trend", h.MetricTrend)
	protected.GET("/risk-alerts", h.ListRisks)
	protected.POST("/risk-alerts/:id/handle", h.HandleRisk)
	protected.GET("/dashboard/summary", h.Dashboard)

	// 提醒路由
	protected.GET("/reminders", h.ListReminders)
	protected.POST("/reminders", h.CreateReminder)
	protected.GET("/reminders/:id", h.GetReminder)
	protected.PUT("/reminders/:id", h.UpdateReminder)
	protected.POST("/reminders/:id/complete", h.CompleteReminder)
	protected.POST("/reminders/:id/cancel", h.CancelReminder)
}

func getHealthDB(p *provider.Provider) *gorm.DB {
	if p == nil || p.DB == nil {
		return nil
	}
	return p.DB.Default()
}

func temporalClient(p *provider.Provider) client.Client {
	if p == nil || p.Config == nil || !p.Config.Temporal.Enabled {
		return nil
	}
	return p.TemporalClient
}

func temporalTaskQueue(p *provider.Provider) string {
	if p == nil || p.Config == nil || p.Config.Temporal.TaskQueue == "" {
		return "health-ai"
	}
	return p.Config.Temporal.TaskQueue
}

// ========== 请求结构体 ==========

type familyMemberRequest struct {
	Name         string `json:"name" binding:"required" label:"成员姓名"`
	Relationship string `json:"relationship" label:"关系"`
	Gender       string `json:"gender" label:"性别"`
	BirthDate    string `json:"birth_date" label:"出生日期"`
	Phone        string `json:"phone" label:"手机号"`
	Note         string `json:"note" label:"备注"`
	IsDefault    bool   `json:"is_default" label:"默认成员"`
}

type textMaterialRequest struct {
	FamilyMemberID string `json:"family_member_id" label:"家庭成员ID"`
	Title          string `json:"title" label:"标题"`
	Content        string `json:"content" label:"内容"`
	TextContent    string `json:"text_content" label:"材料文本"`
}

type createHealthRecordRequest struct {
	FamilyMemberID string              `json:"family_member_id" label:"家庭成员ID"`
	Title          string              `json:"title" binding:"required" label:"标题"`
	Category       string              `json:"category" label:"类别"`
	Summary        string              `json:"summary" label:"摘要"`
	OccurredAt     string              `json:"occurred_at" label:"发生时间"`
	Data           datatype.JSONMap    `json:"data" label:"记录数据"`
	Metrics        []health.MetricDraft `json:"metrics" label:"指标"`
}

type handleRiskRequest struct {
	Status string `json:"status" label:"状态"`
}

type ignoreDraftRequest struct {
	Reason string `json:"reason" label:"忽略原因"`
}

type editConfirmDraftRequest struct {
	Title         string              `json:"title" label:"标题"`
	Category      string              `json:"category" label:"类别"`
	Summary       string              `json:"summary" label:"摘要"`
	OccurredAt    string              `json:"occurred_at" label:"发生时间"`
	Metrics       []health.MetricDraft `json:"metrics" label:"指标"`
	ConfirmedData datatype.JSONMap    `json:"confirmed_data" label:"确认数据"`
}

type createReminderRequest struct {
	FamilyMemberID string `json:"family_member_id" label:"家庭成员ID"`
	ReminderType   string `json:"reminder_type" binding:"required" label:"提醒类型"`
	Title          string `json:"title" binding:"required" label:"标题"`
	Description    string `json:"description" label:"描述"`
	ScheduledAt    string `json:"scheduled_at" binding:"required" label:"计划时间"`
	Frequency      string `json:"frequency" label:"频率"`
	RelatedID      string `json:"related_id" label:"关联ID"`
	RelatedType    string `json:"related_type" label:"关联类型"`
}

type updateReminderRequest struct {
	Title       string `json:"title" label:"标题"`
	Description string `json:"description" label:"描述"`
	ScheduledAt string `json:"scheduled_at" label:"计划时间"`
	Frequency   string `json:"frequency" label:"频率"`
}

// ========== 家庭成员 Handler ==========

func (h *HealthHandler) ListFamilyMembers(c *gin.Context) {
	items, err := h.familySvc.ListFamilyMembers(c.Request.Context(), reqctx.GetUserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, gin.H{"list": items})
}

func (h *HealthHandler) CreateFamilyMember(c *gin.Context) {
	var req familyMemberRequest
	if err := validation.BindJSON(c, &req); err != nil {
		response.Fail(c, err)
		return
	}
	member, err := h.familySvc.CreateFamilyMember(c.Request.Context(), health.CreateFamilyMemberInput{
		UserID:       reqctx.GetUserID(c),
		Name:         req.Name,
		Relationship: req.Relationship,
		Gender:       req.Gender,
		BirthDate:    req.BirthDate,
		Phone:        req.Phone,
		Note:         req.Note,
		IsDefault:    req.IsDefault,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, member)
}

func (h *HealthHandler) UpdateFamilyMember(c *gin.Context) {
	var req familyMemberRequest
	if err := validation.BindJSON(c, &req); err != nil {
		response.Fail(c, err)
		return
	}
	member, err := h.familySvc.UpdateFamilyMember(c.Request.Context(), c.Param("id"), health.UpdateFamilyMemberInput{
		UserID:       reqctx.GetUserID(c),
		Name:         req.Name,
		Relationship: req.Relationship,
		Gender:       req.Gender,
		BirthDate:    req.BirthDate,
		Phone:        req.Phone,
		Note:         req.Note,
		IsDefault:    req.IsDefault,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, member)
}

func (h *HealthHandler) DeleteFamilyMember(c *gin.Context) {
	if err := h.familySvc.DeleteFamilyMember(c.Request.Context(), reqctx.GetUserID(c), c.Param("id")); err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

// ========== 材料 Handler ==========

func (h *HealthHandler) CreateTextMaterial(c *gin.Context) {
	var req textMaterialRequest
	if err := validation.BindJSON(c, &req); err != nil {
		response.Fail(c, err)
		return
	}
	textContent := req.TextContent
	if textContent == "" {
		textContent = req.Content
	}
	material, err := h.materialSvc.CreateTextMaterial(c.Request.Context(), health.UploadTextMaterialInput{
		UserID:         reqctx.GetUserID(c),
		FamilyMemberID: req.FamilyMemberID,
		Title:          req.Title,
		TextContent:    textContent,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	status, err := h.materialSvc.GetMaterialStatus(c.Request.Context(), reqctx.GetUserID(c), material.ID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, status)
}

func (h *HealthHandler) UploadMaterial(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, errors.InvalidParams().WithMessage("上传文件不能为空").WithHTTPStatus(http.StatusUnprocessableEntity))
		return
	}
	material, err := h.materialSvc.CreateUploadedMaterial(c.Request.Context(), health.UploadFileMaterialInput{
		UserID:         reqctx.GetUserID(c),
		FamilyMemberID: c.PostForm("family_member_id"),
		Title:          c.PostForm("title"),
		File:           file,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	status, err := h.materialSvc.GetMaterialStatus(c.Request.Context(), reqctx.GetUserID(c), material.ID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, status)
}

func (h *HealthHandler) ListMaterials(c *gin.Context) {
	items, err := h.materialSvc.ListMaterials(c.Request.Context(), reqctx.GetUserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, gin.H{"list": items})
}

func (h *HealthHandler) GetMaterial(c *gin.Context) {
	material, err := h.materialSvc.GetMaterial(c.Request.Context(), reqctx.GetUserID(c), c.Param("id"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, material)
}

func (h *HealthHandler) ParseStatus(c *gin.Context) {
	status, err := h.materialSvc.GetMaterialStatus(c.Request.Context(), reqctx.GetUserID(c), c.Param("id"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, status)
}

func (h *HealthHandler) ReparseMaterial(c *gin.Context) {
	material, err := h.materialSvc.ReparseMaterial(c.Request.Context(), reqctx.GetUserID(c), c.Param("id"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	status, err := h.materialSvc.GetMaterialStatus(c.Request.Context(), reqctx.GetUserID(c), material.ID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, status)
}

// ========== 归档草稿 Handler ==========

func (h *HealthHandler) ListDrafts(c *gin.Context) {
	items, err := h.archiveSvc.ListDrafts(c.Request.Context(), reqctx.GetUserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, gin.H{"list": items})
}

func (h *HealthHandler) ConfirmDraft(c *gin.Context) {
	// 如果有 Temporal，使用异步流程
	if h.temporalClient != nil {
		traceID := uuid.NewString()
		workflowID := "healthai-archive-confirm-" + c.Param("id") + "-" + traceID
		_, err := h.temporalClient.ExecuteWorkflow(c.Request.Context(), client.StartWorkflowOptions{
			ID:        workflowID,
			TaskQueue: h.temporalQueue,
		}, temporalworker.WorkflowArchiveConfirm, temporalworker.ArchiveConfirmWorkflowInput{
			TraceID: traceID,
			UserID:  reqctx.GetUserID(c),
			DraftID: c.Param("id"),
		})
		if err != nil {
			response.Fail(c, err)
			return
		}
		c.JSON(http.StatusAccepted, response.Response{
			Code:    0,
			Message: "ok",
			Data: gin.H{
				"workflow_id": workflowID,
				"trace_id":    traceID,
				"status":      "processing",
			},
			RequestID: reqctx.GetRequestID(c),
		})
		return
	}

	// 同步确认
	confirmation, err := h.archiveSvc.ConfirmDraft(c.Request.Context(), reqctx.GetUserID(c), c.Param("id"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, confirmation)
}

func (h *HealthHandler) EditConfirmDraft(c *gin.Context) {
	var req editConfirmDraftRequest
	if err := validation.BindJSON(c, &req); err != nil {
		response.Fail(c, err)
		return
	}
	confirmation, err := h.archiveSvc.EditConfirmDraft(c.Request.Context(), health.EditConfirmInput{
		UserID:        reqctx.GetUserID(c),
		DraftID:       c.Param("id"),
		Title:         req.Title,
		Category:      req.Category,
		Summary:       req.Summary,
		OccurredAt:    req.OccurredAt,
		Metrics:       req.Metrics,
		ConfirmedData: req.ConfirmedData,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, confirmation)
}

func (h *HealthHandler) IgnoreDraft(c *gin.Context) {
	var req ignoreDraftRequest
	if c.Request.ContentLength > 0 {
		if err := validation.BindJSON(c, &req); err != nil {
			response.Fail(c, err)
			return
		}
	}
	confirmation, err := h.archiveSvc.IgnoreDraft(c.Request.Context(), reqctx.GetUserID(c), c.Param("id"), req.Reason)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, confirmation)
}

// ========== 健康档案 Handler ==========

func (h *HealthHandler) ListRecords(c *gin.Context) {
	items, err := h.recordSvc.ListRecords(c.Request.Context(), reqctx.GetUserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, gin.H{"list": items})
}

func (h *HealthHandler) CreateHealthRecord(c *gin.Context) {
	var req createHealthRecordRequest
	if err := validation.BindJSON(c, &req); err != nil {
		response.Fail(c, err)
		return
	}
	record, err := h.recordSvc.CreateHealthRecord(c.Request.Context(), health.CreateHealthRecordInput{
		UserID:         reqctx.GetUserID(c),
		FamilyMemberID: req.FamilyMemberID,
		Title:          req.Title,
		Category:       req.Category,
		Summary:        req.Summary,
		OccurredAt:     req.OccurredAt,
		Data:           req.Data,
		Metrics:        req.Metrics,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, record)
}

func (h *HealthHandler) GetRecord(c *gin.Context) {
	record, err := h.recordSvc.GetRecord(c.Request.Context(), reqctx.GetUserID(c), c.Param("id"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, record)
}

func (h *HealthHandler) ListTimeline(c *gin.Context) {
	items, err := h.recordSvc.ListTimeline(c.Request.Context(), reqctx.GetUserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, gin.H{"list": items})
}

func (h *HealthHandler) MetricTrend(c *gin.Context) {
	metricCode := c.Param("metric")
	if metricCode == "" {
		metricCode = c.Param("metric_code")
	}
	points, err := h.recordSvc.MetricTrend(c.Request.Context(), reqctx.GetUserID(c), metricCode)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, gin.H{"points": points})
}

// ========== 风险 Handler ==========

func (h *HealthHandler) ListRisks(c *gin.Context) {
	items, err := h.riskSvc.ListRisks(c.Request.Context(), reqctx.GetUserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, gin.H{"list": items})
}

func (h *HealthHandler) HandleRisk(c *gin.Context) {
	var req handleRiskRequest
	if c.Request.ContentLength > 0 {
		if err := validation.BindJSON(c, &req); err != nil {
			response.Fail(c, err)
			return
		}
	}
	alert, err := h.riskSvc.HandleRisk(c.Request.Context(), reqctx.GetUserID(c), c.Param("id"), req.Status)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, alert)
}

// ========== Dashboard Handler ==========

func (h *HealthHandler) Dashboard(c *gin.Context) {
	out, err := h.recordSvc.DashboardData(c.Request.Context(), reqctx.GetUserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, out)
}

// ========== 提醒 Handler ==========

func (h *HealthHandler) ListReminders(c *gin.Context) {
	items, err := h.reminderSvc.ListReminders(c.Request.Context(), reqctx.GetUserID(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, gin.H{"list": items})
}

func (h *HealthHandler) GetReminder(c *gin.Context) {
	reminder, err := h.reminderSvc.GetReminder(c.Request.Context(), reqctx.GetUserID(c), c.Param("id"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, reminder)
}

func (h *HealthHandler) CreateReminder(c *gin.Context) {
	var req createReminderRequest
	if err := validation.BindJSON(c, &req); err != nil {
		response.Fail(c, err)
		return
	}

	scheduledAt, err := time.Parse(time.RFC3339, req.ScheduledAt)
	if err != nil {
		response.Fail(c, errors.InvalidParams().WithMessage("无效的计划时间格式"))
		return
	}

	reminder, err := h.reminderSvc.CreateReminder(c.Request.Context(), health.CreateReminderInput{
		UserID:         reqctx.GetUserID(c),
		FamilyMemberID: req.FamilyMemberID,
		ReminderType:   req.ReminderType,
		Title:          req.Title,
		Description:    req.Description,
		ScheduledAt:    scheduledAt,
		Frequency:      req.Frequency,
		RelatedID:      req.RelatedID,
		RelatedType:    req.RelatedType,
	})
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, reminder)
}

func (h *HealthHandler) UpdateReminder(c *gin.Context) {
	var req updateReminderRequest
	if err := validation.BindJSON(c, &req); err != nil {
		response.Fail(c, err)
		return
	}

	input := health.UpdateReminderInput{
		Title:       req.Title,
		Description: req.Description,
		Frequency:   req.Frequency,
	}

	if req.ScheduledAt != "" {
		scheduledAt, err := time.Parse(time.RFC3339, req.ScheduledAt)
		if err != nil {
			response.Fail(c, errors.InvalidParams().WithMessage("无效的计划时间格式"))
			return
		}
		input.ScheduledAt = scheduledAt
	}

	reminder, err := h.reminderSvc.UpdateReminder(c.Request.Context(), reqctx.GetUserID(c), c.Param("id"), input)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, reminder)
}

func (h *HealthHandler) CompleteReminder(c *gin.Context) {
	reminder, err := h.reminderSvc.CompleteReminder(c.Request.Context(), reqctx.GetUserID(c), c.Param("id"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, reminder)
}

func (h *HealthHandler) CancelReminder(c *gin.Context) {
	reminder, err := h.reminderSvc.CancelReminder(c.Request.Context(), reqctx.GetUserID(c), c.Param("id"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.Success(c, reminder)
}