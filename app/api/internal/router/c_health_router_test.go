package router

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"github.com/zhimma/grove/internal/config"
	appmiddleware "github.com/zhimma/grove/internal/middleware"
	"github.com/zhimma/grove/internal/model"
	"github.com/zhimma/grove/internal/provider"
	"github.com/zhimma/grove/pkg/database"
)

func TestCHealthAuthMeAndProtectedRoutes(t *testing.T) {
	engine, _ := newCHealthTestEngine(t)

	missingToken := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	engine.ServeHTTP(missingToken, req)
	if missingToken.Code != http.StatusUnauthorized {
		t.Fatalf("expected /me to require token, got %d body=%s", missingToken.Code, missingToken.Body.String())
	}

	smsResp := performAPIJSON(t, engine, http.MethodPost, "/api/v1/auth/sms-code", map[string]any{
		"phone": "13800138000",
	}, "")
	assertAPICode(t, smsResp, 0)

	loginResp := performAPIJSON(t, engine, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"phone": "13800138000",
		"code":  "123456",
	}, "")
	assertAPICode(t, loginResp, 0)
	loginData := loginResp["data"].(map[string]any)
	token := loginData["access_token"].(string)
	if token == "" || loginData["refresh_token"].(string) == "" {
		t.Fatalf("expected token pair, got %#v", loginResp)
	}
	if loginData["token"].(string) != token {
		t.Fatalf("expected frontend token alias, got %#v", loginResp)
	}

	meResp := performAPIJSON(t, engine, http.MethodGet, "/api/v1/me", nil, token)
	assertAPICode(t, meResp, 0)
	meData := meResp["data"].(map[string]any)
	if meData["phone"] != "13800138000" {
		t.Fatalf("expected me phone, got %#v", meResp)
	}
	membersResp := performAPIJSON(t, engine, http.MethodGet, "/api/v1/family-members", nil, token)
	assertAPICode(t, membersResp, 0)
	if len(membersResp["data"].(map[string]any)["list"].([]any)) != 1 {
		t.Fatalf("expected default self family member: %#v", membersResp)
	}

	refreshResp := performAPIJSON(t, engine, http.MethodPost, "/api/v1/auth/refresh", map[string]any{
		"refresh_token": loginData["refresh_token"],
	}, "")
	assertAPICode(t, refreshResp, 0)
	if refreshResp["data"].(map[string]any)["access_token"].(string) == "" {
		t.Fatalf("expected refreshed access token: %#v", refreshResp)
	}

	compatResp := performAPIJSON(t, engine, http.MethodPost, "/api/v1/auth/access-token", map[string]any{
		"user_id": "api-user",
	}, "")
	assertAPICode(t, compatResp, 0)
}

func TestCHealthRejectsInvalidSMSCode(t *testing.T) {
	engine, _ := newCHealthTestEngine(t)

	resp := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/phone-login", strings.NewReader(`{"phone":"13800138000","code":"000000"}`))
	req.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(resp, req)
	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("expected invalid code to return 401, got %d body=%s", resp.Code, resp.Body.String())
	}
}

func TestCHealthFamilyMembersAreUserIsolated(t *testing.T) {
	engine, _ := newCHealthTestEngine(t)
	userOne := loginAPIUser(t, engine, "13800138001")
	userTwo := loginAPIUser(t, engine, "13800138002")

	createResp := performAPIJSON(t, engine, http.MethodPost, "/api/v1/family-members", map[string]any{
		"name":         "Mother",
		"relationship": "mother",
		"gender":       "female",
	}, userOne)
	assertAPICode(t, createResp, 0)
	memberID := createResp["data"].(map[string]any)["id"].(string)

	ownerList := performAPIJSON(t, engine, http.MethodGet, "/api/v1/family-members", nil, userOne)
	assertAPICode(t, ownerList, 0)
	if len(ownerList["data"].(map[string]any)["list"].([]any)) != 2 {
		t.Fatalf("expected owner to see default plus created member: %#v", ownerList)
	}

	otherList := performAPIJSON(t, engine, http.MethodGet, "/api/v1/family-members", nil, userTwo)
	assertAPICode(t, otherList, 0)
	if len(otherList["data"].(map[string]any)["list"].([]any)) != 1 {
		t.Fatalf("expected other user isolation: %#v", otherList)
	}

	otherDelete := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/family-members/"+memberID, nil)
	req.Header.Set("Authorization", "Bearer "+userTwo)
	engine.ServeHTTP(otherDelete, req)
	if otherDelete.Code != http.StatusNotFound {
		t.Fatalf("expected other user delete to 404, got %d body=%s", otherDelete.Code, otherDelete.Body.String())
	}
}

func TestCHealthMaterialParseSuccessAndFailure(t *testing.T) {
	engine, db := newCHealthTestEngine(t)
	token := loginAPIUser(t, engine, "13800138003")

	textResp := performAPIJSON(t, engine, http.MethodPost, "/api/v1/health-inputs", map[string]any{
		"title":   "体检报告",
		"content": "尿酸 530 umol/L，建议复查。",
	}, token)
	assertAPICode(t, textResp, 0)
	materialData := textResp["data"].(map[string]any)
	materialID := materialData["id"].(string)
	if materialData["parse_status"] != "succeeded" {
		t.Fatalf("expected parse success, got %#v", textResp)
	}
	if materialData["flow_status"] != "succeeded" || materialData["flow_trace_id"] == "" {
		t.Fatalf("expected flow run metadata on material create, got %#v", textResp)
	}

	statusResp := performAPIJSON(t, engine, http.MethodGet, "/api/v1/materials/"+materialID+"/parse-status", nil, token)
	assertAPICode(t, statusResp, 0)
	statusData := statusResp["data"].(map[string]any)
	if statusData["parse_status"] != "succeeded" {
		t.Fatalf("expected succeeded status: %#v", statusResp)
	}
	if statusData["flow_status"] != "succeeded" || statusData["flow_trace_id"] == "" {
		t.Fatalf("expected succeeded flow status: %#v", statusResp)
	}

	draftsResp := performAPIJSON(t, engine, http.MethodGet, "/api/v1/archive-drafts", nil, token)
	assertAPICode(t, draftsResp, 0)
	if len(draftsResp["data"].(map[string]any)["list"].([]any)) != 1 {
		t.Fatalf("expected parser to create one draft: %#v", draftsResp)
	}

	materialsResp := performAPIJSON(t, engine, http.MethodGet, "/api/v1/materials", nil, token)
	assertAPICode(t, materialsResp, 0)
	if len(materialsResp["data"].(map[string]any)["list"].([]any)) != 1 {
		t.Fatalf("expected material alias list: %#v", materialsResp)
	}

	var taskCount int64
	if err := db.Model(&model.AITaskLog{}).Where("material_id = ? AND status = ?", materialID, "succeeded").Count(&taskCount).Error; err != nil {
		t.Fatalf("count ai task logs: %v", err)
	}
	if taskCount != 1 {
		t.Fatalf("expected successful task log, got %d", taskCount)
	}

	failResp := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/health-inputs", strings.NewReader(`{"title":"坏报告","text_content":"mock_fail"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	engine.ServeHTTP(failResp, req)
	if failResp.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected parse failure to return 422, got %d body=%s", failResp.Code, failResp.Body.String())
	}

	if err := db.Model(&model.AITaskLog{}).Where("status = ?", "failed").Count(&taskCount).Error; err != nil {
		t.Fatalf("count failed ai task logs: %v", err)
	}
	if taskCount != 1 {
		t.Fatalf("expected failed task log, got %d", taskCount)
	}
}

func TestCHealthArchiveStateMachineCreatesRecordsMetricsTimelineAndRisk(t *testing.T) {
	engine, _ := newCHealthTestEngine(t)
	token := loginAPIUser(t, engine, "13800138004")

	textResp := performAPIJSON(t, engine, http.MethodPost, "/api/v1/health-inputs", map[string]any{
		"title":        "尿酸报告",
		"text_content": "uric acid 530 umol/L",
	}, token)
	assertAPICode(t, textResp, 0)
	recordsBeforeConfirm := performAPIJSON(t, engine, http.MethodGet, "/api/v1/health-records", nil, token)
	assertAPICode(t, recordsBeforeConfirm, 0)
	if len(recordsBeforeConfirm["data"].(map[string]any)["list"].([]any)) != 0 {
		t.Fatalf("expected no formal health record before archive confirm: %#v", recordsBeforeConfirm)
	}

	draftsResp := performAPIJSON(t, engine, http.MethodGet, "/api/v1/archive-drafts", nil, token)
	assertAPICode(t, draftsResp, 0)
	draftID := draftsResp["data"].(map[string]any)["list"].([]any)[0].(map[string]any)["id"].(string)

	confirmResp := performAPIJSON(t, engine, http.MethodPost, "/api/v1/archive-drafts/"+draftID+"/confirm", nil, token)
	assertAPICode(t, confirmResp, 0)
	recordID := confirmResp["data"].(map[string]any)["health_record_id"].(string)
	if recordID == "" {
		t.Fatalf("expected health record id: %#v", confirmResp)
	}

	secondConfirm := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/archive-drafts/"+draftID+"/confirm", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	engine.ServeHTTP(secondConfirm, req)
	if secondConfirm.Code != http.StatusConflict {
		t.Fatalf("expected second confirm conflict, got %d body=%s", secondConfirm.Code, secondConfirm.Body.String())
	}

	recordsResp := performAPIJSON(t, engine, http.MethodGet, "/api/v1/health-records", nil, token)
	assertAPICode(t, recordsResp, 0)
	if len(recordsResp["data"].(map[string]any)["list"].([]any)) != 1 {
		t.Fatalf("expected one record: %#v", recordsResp)
	}

	recordIDFromList := recordsResp["data"].(map[string]any)["list"].([]any)[0].(map[string]any)["id"].(string)
	recordResp := performAPIJSON(t, engine, http.MethodGet, "/api/v1/health-records/"+recordIDFromList, nil, token)
	assertAPICode(t, recordResp, 0)

	timelineResp := performAPIJSON(t, engine, http.MethodGet, "/api/v1/health-timeline", nil, token)
	assertAPICode(t, timelineResp, 0)
	if len(timelineResp["data"].(map[string]any)["list"].([]any)) != 1 {
		t.Fatalf("expected one timeline event: %#v", timelineResp)
	}

	trendResp := performAPIJSON(t, engine, http.MethodGet, "/api/v1/metrics/uric_acid/trend", nil, token)
	assertAPICode(t, trendResp, 0)
	trendPoints := trendResp["data"].(map[string]any)["points"].([]any)
	if len(trendPoints) != 1 || trendPoints[0].(map[string]any)["status"] != "critical" {
		t.Fatalf("expected critical uric acid trend point: %#v", trendResp)
	}

	riskResp := performAPIJSON(t, engine, http.MethodGet, "/api/v1/risk-alerts", nil, token)
	assertAPICode(t, riskResp, 0)
	risks := riskResp["data"].(map[string]any)["list"].([]any)
	if len(risks) != 1 || risks[0].(map[string]any)["severity"] != "high" {
		t.Fatalf("expected high uric acid risk: %#v", riskResp)
	}
	handleResp := performAPIJSON(t, engine, http.MethodPost, "/api/v1/risk-alerts/"+risks[0].(map[string]any)["id"].(string)+"/handle", map[string]any{
		"status": "handled",
	}, token)
	assertAPICode(t, handleResp, 0)
	if handleResp["data"].(map[string]any)["status"] != "handled" {
		t.Fatalf("expected handled risk: %#v", handleResp)
	}

	dashboardResp := performAPIJSON(t, engine, http.MethodGet, "/api/v1/dashboard/summary", nil, token)
	assertAPICode(t, dashboardResp, 0)
	dashboard := dashboardResp["data"].(map[string]any)
	if dashboard["record_count"].(float64) != 1 || dashboard["open_risk_count"].(float64) != 0 {
		t.Fatalf("expected dashboard to reflect handled risk and confirmed record: %#v", dashboardResp)
	}
}

func TestCHealthEditConfirmIgnoreTrendRiskAndDashboard(t *testing.T) {
	engine, _ := newCHealthTestEngine(t)
	token := loginAPIUser(t, engine, "13800138005")

	first := performAPIJSON(t, engine, http.MethodPost, "/api/v1/health-inputs", map[string]any{
		"title":        "初次尿酸",
		"text_content": "尿酸 410 umol/L",
	}, token)
	assertAPICode(t, first, 0)
	second := performAPIJSON(t, engine, http.MethodPost, "/api/v1/health-inputs", map[string]any{
		"title":        "复查尿酸",
		"text_content": "尿酸 520 umol/L",
	}, token)
	assertAPICode(t, second, 0)

	drafts := performAPIJSON(t, engine, http.MethodGet, "/api/v1/archive-drafts", nil, token)
	assertAPICode(t, drafts, 0)
	list := drafts["data"].(map[string]any)["list"].([]any)
	if len(list) != 2 {
		t.Fatalf("expected two drafts: %#v", drafts)
	}

	editDraftID := list[0].(map[string]any)["id"].(string)
	ignoreDraftID := list[1].(map[string]any)["id"].(string)
	editResp := performAPIJSON(t, engine, http.MethodPost, "/api/v1/archive-drafts/"+editDraftID+"/edit-confirm", map[string]any{
		"title":    "编辑后尿酸报告",
		"summary":  "手动确认尿酸指标",
		"category": "lab_report",
		"metrics": []map[string]any{
			{"code": "uric_acid", "name": "尿酸", "value": 480, "unit": "umol/L", "reference_high": 420},
		},
	}, token)
	assertAPICode(t, editResp, 0)

	ignoreResp := performAPIJSON(t, engine, http.MethodPost, "/api/v1/archive-drafts/"+ignoreDraftID+"/ignore", map[string]any{
		"reason": "重复报告",
	}, token)
	assertAPICode(t, ignoreResp, 0)

	trendResp := performAPIJSON(t, engine, http.MethodGet, "/api/v1/metrics/uric_acid/trend", nil, token)
	assertAPICode(t, trendResp, 0)
	points := trendResp["data"].(map[string]any)["points"].([]any)
	if len(points) != 1 || points[0].(map[string]any)["value"].(float64) != 480 {
		t.Fatalf("expected edited trend point: %#v", trendResp)
	}

	dashboardResp := performAPIJSON(t, engine, http.MethodGet, "/api/v1/dashboard/summary", nil, token)
	assertAPICode(t, dashboardResp, 0)
	dashboard := dashboardResp["data"].(map[string]any)
	if dashboard["record_count"].(float64) != 1 || dashboard["open_risk_count"].(float64) != 1 {
		t.Fatalf("expected dashboard counts from confirmed record: %#v", dashboardResp)
	}
	if _, ok := dashboard["confirmations"].([]any); !ok {
		t.Fatalf("expected frontend dashboard fields: %#v", dashboardResp)
	}
}

func TestCHealthUploadUsesStorageManager(t *testing.T) {
	engine, _ := newCHealthTestEngine(t)
	token := loginAPIUser(t, engine, "13800138006")

	resp := performAPIMultipart(t, engine, "/api/v1/materials/upload", token, map[string]string{
		"title": "上传报告",
	}, "file", "report.txt", []byte("尿酸 530 umol/L"))
	assertAPICode(t, resp, 0)
	data := resp["data"].(map[string]any)
	if data["storage_path"].(string) == "" || data["parse_status"] != "succeeded" {
		t.Fatalf("expected stored uploaded material with parse result: %#v", resp)
	}
}

func TestCHealthManualRecordCreatesTrendAndTimeline(t *testing.T) {
	engine, _ := newCHealthTestEngine(t)
	token := loginAPIUser(t, engine, "13800138007")

	resp := performAPIJSON(t, engine, http.MethodPost, "/api/v1/health-records", map[string]any{
		"title":       "家庭血糖",
		"category":    "vital",
		"summary":     "早餐前记录",
		"occurred_at": "2026-05-09",
		"metrics": []map[string]any{
			{"code": "fasting_glucose", "name": "空腹血糖", "value": 5.8, "unit": "mmol/L", "reference_high": 6.1},
		},
	}, token)
	assertAPICode(t, resp, 0)

	trendResp := performAPIJSON(t, engine, http.MethodGet, "/api/v1/metrics/fasting_glucose/trend", nil, token)
	assertAPICode(t, trendResp, 0)
	if len(trendResp["data"].(map[string]any)["points"].([]any)) != 1 {
		t.Fatalf("expected manual trend point: %#v", trendResp)
	}
}

func TestAgentChatRequiresLogin(t *testing.T) {
	engine, _ := newCHealthTestEngine(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/agent/chat", strings.NewReader(`{"message":"我的尿酸最近怎么样？"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	engine.ServeHTTP(resp, req)
	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d body=%s", resp.Code, resp.Body.String())
	}
}

func TestAgentChatQueryTrendPersistsRunAndToolCall(t *testing.T) {
	engine, db := newCHealthTestEngine(t)
	token := loginAPIUser(t, engine, "13800138008")
	performAPIJSON(t, engine, http.MethodPost, "/api/v1/health-records", map[string]any{
		"title":       "尿酸复查",
		"category":    "lab_report",
		"summary":     "尿酸复查记录",
		"occurred_at": "2026-05-09",
		"metrics": []map[string]any{
			{"code": "uric_acid", "name": "尿酸", "value": 520, "unit": "umol/L", "reference_high": 420},
		},
	}, token)

	chatResp := performAPIJSON(t, engine, http.MethodPost, "/api/v1/agent/chat", map[string]any{
		"message": "我的尿酸最近怎么样？",
	}, token)
	assertAPICode(t, chatResp, 0)
	data := chatResp["data"].(map[string]any)
	if data["intent"] != "trend_query" || data["run_id"] == "" || data["session_id"] == "" {
		t.Fatalf("expected query trend output: %#v", chatResp)
	}
	if len(data["evidence"].([]any)) == 0 {
		t.Fatalf("expected metric evidence: %#v", chatResp)
	}
	var toolCalls int64
	if err := db.Model(&model.AgentToolCall{}).Where("tool_name = ?", "metric_trend").Count(&toolCalls).Error; err != nil {
		t.Fatalf("count tool calls: %v", err)
	}
	if toolCalls != 1 {
		t.Fatalf("expected one metric trend tool call, got %d", toolCalls)
	}
}

func TestAgentChatArchiveAndRecordMetricBoundaries(t *testing.T) {
	engine, db := newCHealthTestEngine(t)
	token := loginAPIUser(t, engine, "13800138009")

	recordResp := performAPIJSON(t, engine, http.MethodPost, "/api/v1/agent/chat", map[string]any{
		"message": "记录今天血压 124/78",
	}, token)
	assertAPICode(t, recordResp, 0)
	recordData := recordResp["data"].(map[string]any)
	if recordData["intent"] != "health_record" {
		t.Fatalf("expected health_record intent: %#v", recordResp)
	}
	var records int64
	if err := db.Model(&model.HealthRecord{}).Count(&records).Error; err != nil {
		t.Fatalf("count records: %v", err)
	}
	if records != 0 {
		t.Fatalf("agent must not create formal health records, got %d", records)
	}
	var drafts int64
	if err := db.Model(&model.ArchiveDraft{}).Where("status = ?", "pending").Count(&drafts).Error; err != nil {
		t.Fatalf("count drafts: %v", err)
	}
	if drafts == 0 {
		t.Fatalf("expected pending draft from agent record input")
	}

	archiveResp := performAPIJSON(t, engine, http.MethodPost, "/api/v1/agent/chat", map[string]any{
		"session_id": recordData["session_id"],
		"message":    "我有哪些待确认？",
	}, token)
	assertAPICode(t, archiveResp, 0)
	archiveData := archiveResp["data"].(map[string]any)
	if archiveData["intent"] != "archive_confirm" || len(archiveData["evidence"].([]any)) == 0 {
		t.Fatalf("expected archive evidence: %#v", archiveResp)
	}
	var messages int64
	if err := db.Model(&model.AgentMessage{}).Count(&messages).Error; err != nil {
		t.Fatalf("count messages: %v", err)
	}
	if messages != 4 {
		t.Fatalf("expected two user and two assistant messages, got %d", messages)
	}
}

func TestAgentSessionIsolation(t *testing.T) {
	engine, _ := newCHealthTestEngine(t)
	userOne := loginAPIUser(t, engine, "13800138010")
	userTwo := loginAPIUser(t, engine, "13800138011")
	chatResp := performAPIJSON(t, engine, http.MethodPost, "/api/v1/agent/chat", map[string]any{
		"message": "我的尿酸最近怎么样？",
	}, userOne)
	assertAPICode(t, chatResp, 0)
	sessionID := chatResp["data"].(map[string]any)["session_id"].(string)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/agent/sessions/"+sessionID+"/messages", nil)
	req.Header.Set("Authorization", "Bearer "+userTwo)
	resp := httptest.NewRecorder()
	engine.ServeHTTP(resp, req)
	if resp.Code != http.StatusNotFound {
		t.Fatalf("expected isolated session to return 404, got %d body=%s", resp.Code, resp.Body.String())
	}
}

func newCHealthTestEngine(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{
		App: config.AppConfig{Name: "grove", Env: "test"},
		Log: config.LogConfig{
			Level:   "error",
			Path:    t.TempDir(),
			Console: false,
			Service: "api-test",
		},
		JWT: config.JWTConfig{
			Secret:             "test-secret",
			Issuer:             "grove",
			AccessExpiryHours:  24,
			RefreshExpiryHours: 168,
		},
		Storage: config.StorageConfig{
			Default: "local",
			Disks: map[string]config.StorageDiskConfig{
				"local": {
					Driver:  "local",
					Root:    t.TempDir(),
					BaseURL: "/storage",
					Prefix:  "api-test",
				},
			},
		},
		API: config.APIConfig{Prefix: "/api/v1", DefaultPerPage: 20, MaxPerPage: 100},
	}

	db := openCHealthTestDB(t)
	p, err := provider.New(cfg, "api", provider.WithAuth(), provider.WithStorage())
	if err != nil {
		t.Fatalf("new provider: %v", err)
	}
	t.Cleanup(func() { _ = p.Close() })
	p.DB = database.NewRepoWithConnections(db, nil)

	engine := gin.New()
	engine.Use(appmiddleware.RequestID(), appmiddleware.RequestMeta("api"), appmiddleware.Recovery())
	New(cfg, p).InstallToEngine(engine)
	return engine, db
}

func openCHealthTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(t.TempDir()+"/api-health.db"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&model.User{},
		&model.UserPhoneProfile{},
		&model.AIFlowRun{},
		&model.ModelCallLog{},
		&model.FamilyMember{},
		&model.HealthSourceMaterial{},
		&model.MaterialParseResult{},
		&model.MedicalDocument{},
		&model.AITaskLog{},
		&model.HealthSemanticSummary{},
		&model.HealthConcernItem{},
		&model.ArchiveDraft{},
		&model.ArchiveConfirmation{},
		&model.HealthRecord{},
		&model.HealthMetricRecord{},
		&model.HealthTimelineEvent{},
		&model.RiskAlert{},
		&model.AgentSession{},
		&model.AgentMessage{},
		&model.AgentRun{},
		&model.AgentStep{},
		&model.AgentToolCall{},
	); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}
	return db
}

func loginAPIUser(t *testing.T, engine *gin.Engine, phone string) string {
	t.Helper()
	resp := performAPIJSON(t, engine, http.MethodPost, "/api/v1/auth/phone-login", map[string]any{
		"phone": phone,
		"code":  "123456",
	}, "")
	assertAPICode(t, resp, 0)
	return resp["data"].(map[string]any)["access_token"].(string)
}

func performAPIJSON(t *testing.T, engine *gin.Engine, method, path string, body any, token string) map[string]any {
	t.Helper()
	var reader *strings.Reader
	if body == nil {
		reader = strings.NewReader("")
	} else {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = strings.NewReader(string(raw))
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp := httptest.NewRecorder()
	engine.ServeHTTP(resp, req)
	if resp.Code < 200 || resp.Code >= 300 {
		t.Fatalf("%s %s returned %d body=%s", method, path, resp.Code, resp.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v body=%s", err, resp.Body.String())
	}
	return payload
}

func performAPIMultipart(t *testing.T, engine *gin.Engine, path, token string, fields map[string]string, fieldName, filename string, content []byte) map[string]any {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			t.Fatalf("write field: %v", err)
		}
	}
	part, err := writer.CreateFormFile(fieldName, filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("write file content: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, path, &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp := httptest.NewRecorder()
	engine.ServeHTTP(resp, req)
	if resp.Code < 200 || resp.Code >= 300 {
		t.Fatalf("POST %s returned %d body=%s", path, resp.Code, resp.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v body=%s", err, resp.Body.String())
	}
	return payload
}

func assertAPICode(t *testing.T, payload map[string]any, code int) {
	t.Helper()
	if got := int(payload["code"].(float64)); got != code {
		t.Fatalf("expected response code %d, got %#v", code, payload)
	}
}

func seedCHealthUser(t *testing.T, db *gorm.DB, id, phone string) {
	t.Helper()
	now := model.User{
		Base:  model.Base{ID: id},
		Name:  phone,
		Email: phone + "@phone.local",
	}
	if err := db.WithContext(context.Background()).Create(&now).Error; err != nil {
		t.Fatalf("seed user: %v", err)
	}
}
