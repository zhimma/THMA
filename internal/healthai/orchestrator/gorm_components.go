package orchestrator

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/zhimma/grove/internal/datatype"
	"github.com/zhimma/grove/internal/healthai/governance"
	"github.com/zhimma/grove/internal/model"
)

type GormFlowRegistry struct {
	db *gorm.DB
}

func NewGormFlowRegistry(db *gorm.DB) *GormFlowRegistry {
	return &GormFlowRegistry{db: db}
}

func (r *GormFlowRegistry) GetFlow(ctx context.Context, flowType FlowType) (FlowSpec, error) {
	var flow model.AIFlowDefinition
	if err := r.db.WithContext(ctx).
		Where("flow_type = ? AND status = ?", string(flowType), "active").
		Order("created_at DESC").
		First(&flow).Error; err != nil {
		return FlowSpec{}, err
	}

	return FlowSpec{
		Code:        flow.Code,
		Type:        FlowType(flow.FlowType),
		Version:     flow.Version,
		PromptCodes: []string(flow.PromptCodes),
		SchemaCodes: []string(flow.SchemaCodes),
		ContextPolicy: ContextPolicy{
			UseStructuredFacts: boolFromMap(flow.ContextPolicy, "use_structured_facts"),
			UseHealthMemory:    boolFromMap(flow.ContextPolicy, "use_health_memory"),
			UsePersonalRAG:     boolFromMap(flow.ContextPolicy, "use_personal_rag"),
			UsePublicKnowledge: boolFromMap(flow.ContextPolicy, "use_public_knowledge"),
			RecentMessageLimit: intFromMap(flow.ContextPolicy, "recent_message_limit"),
		},
		Enabled: flow.Status == "active",
	}, nil
}

type GormGovernance struct {
	db *gorm.DB
}

func NewGormGovernance(db *gorm.DB) *GormGovernance {
	return &GormGovernance{db: db}
}

func (g *GormGovernance) ValidateOutput(ctx context.Context, spec FlowSpec, result RunResult) error {
	if g == nil || g.db == nil {
		return nil
	}
	for _, schemaCode := range spec.SchemaCodes {
		var contract model.AISchemaContract
		err := g.db.WithContext(ctx).
			Where("code = ? AND status = ?", schemaCode, "active").
			Order("created_at DESC").
			First(&contract).Error
		if err != nil {
			if isMissingTableError(err) {
				return nil
			}
			return err
		}
		if err := governance.ValidateJSONMap(contract.Schema, result.Output); err != nil {
			return err
		}
	}
	return nil
}

func (g *GormGovernance) LogTrace(ctx context.Context, req RunRequest, result RunResult, runErr error) error {
	status := result.Status
	if status == "" {
		status = "succeeded"
	}
	errText := ""
	if runErr != nil {
		status = "failed"
		errText = runErr.Error()
	}
	finishedAt := result.FinishedAt
	if finishedAt.IsZero() && runErr == nil {
		finishedAt = time.Now()
	}

	run := model.AIFlowRun{
		TraceID:         req.TraceID,
		UserID:          req.UserID,
		FamilyMemberID:  req.FamilyMemberID,
		FlowCode:        defaultString(result.FlowCode, string(req.FlowType)),
		FlowType:        string(req.FlowType),
		FlowVersion:     result.FlowVersion,
		Status:          status,
		InputSnapshot:   nonNilMap(req.Input),
		ContextSnapshot: datatype.JSONMap{},
		OutputSnapshot:  nonNilMap(result.Output),
		Error:           errText,
		StartedAt:       req.StartedAt,
	}
	if !finishedAt.IsZero() {
		run.FinishedAt = &finishedAt
	}
	return g.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "trace_id"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"status", "output_snapshot", "error", "finished_at", "updated_at",
			}),
		}).Create(&run).Error; err != nil {
			if isMissingTableError(err) {
				return nil
			}
			return err
		}
		if err := g.logModelCalls(ctx, tx, req, result, runErr); err != nil {
			return err
		}
		if runErr != nil || status == "failed" {
			if err := g.createEvalSample(ctx, tx, req, result, errText); err != nil && !isMissingTableError(err) {
				return err
			}
		}
		return nil
	})
}

func (g *GormGovernance) logModelCalls(ctx context.Context, tx *gorm.DB, req RunRequest, result RunResult, runErr error) error {
	for _, call := range result.ModelCalls {
		status := defaultString(call.Status, "succeeded")
		errText := call.Error
		if runErr != nil && errText == "" {
			status = "failed"
			errText = runErr.Error()
		}
		finishedAt := result.FinishedAt
		if finishedAt.IsZero() {
			finishedAt = time.Now()
		}
		log := model.ModelCallLog{
			TraceID:          req.TraceID,
			UserID:           req.UserID,
			FamilyMemberID:   req.FamilyMemberID,
			TaskType:         defaultString(call.TaskType, string(req.FlowType)),
			Provider:         call.Provider,
			Model:            call.Model,
			PromptVersion:    call.PromptVersion,
			InputSnapshot:    nonNilMap(call.InputSnapshot),
			OutputSnapshot:   nonNilMap(call.OutputSnapshot),
			PromptTokens:     call.PromptTokens,
			CompletionTokens: call.CompletionTokens,
			TotalTokens:      call.TotalTokens,
			LatencyMS:        call.LatencyMS,
			Status:           status,
			Error:            errText,
			StartedAt:        req.StartedAt,
			FinishedAt:       &finishedAt,
		}
		if len(result.ModelCalls) > 0 && len(result.ModelCalls[0].InputSnapshot) > 0 {
			if promptCode, ok := result.ModelCalls[0].InputSnapshot["prompt_code"].(string); ok {
				log.PromptCode = promptCode
			}
		}
		if err := tx.WithContext(ctx).Create(&log).Error; err != nil {
			if isMissingTableError(err) {
				return nil
			}
			return err
		}
	}
	return nil
}

func (g *GormGovernance) createEvalSample(ctx context.Context, tx *gorm.DB, req RunRequest, result RunResult, errText string) error {
	sample := model.AIEvaluationSample{
		TraceID:          req.TraceID,
		UserID:           req.UserID,
		TaskType:         string(req.FlowType),
		InputSnapshot:    nonNilMap(req.Input),
		OutputSnapshot:   nonNilMap(result.Output),
		ExpectedSnapshot: datatype.JSONMap{"error": errText},
		ReviewStatus:     "pending",
	}
	return tx.WithContext(ctx).Create(&sample).Error
}

func isMissingTableError(err error) bool {
	if err == nil {
		return false
	}
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "no such table") || strings.Contains(text, "does not exist")
}

func boolFromMap(values datatype.JSONMap, key string) bool {
	v, ok := values[key]
	if !ok {
		return false
	}
	switch typed := v.(type) {
	case bool:
		return typed
	default:
		return false
	}
}

func intFromMap(values datatype.JSONMap, key string) int {
	v, ok := values[key]
	if !ok {
		return 0
	}
	switch typed := v.(type) {
	case int:
		return typed
	case int64:
		return int(typed)
	case float64:
		return int(typed)
	default:
		return 0
	}
}

func nonNilMap(values datatype.JSONMap) datatype.JSONMap {
	if values == nil {
		return datatype.JSONMap{}
	}
	return values
}

func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
