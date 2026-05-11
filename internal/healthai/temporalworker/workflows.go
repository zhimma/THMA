package temporalworker

import (
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	WorkflowReportAnalysis    = "healthai.report_analysis"
	WorkflowArchiveConfirm    = "healthai.archive_confirm"
	WorkflowRiskEvaluate      = "healthai.risk_evaluate"
	WorkflowMemoryUpdate      = "healthai.memory_update"
	WorkflowReminder          = "healthai.reminder"
	WorkflowPeriodicReport    = "healthai.periodic_report"
	ActivityAnalyzeReport     = "healthai.activity.analyze_report"
	ActivityConfirmArchive    = "healthai.activity.confirm_archive"
	ActivityEvaluateRisk      = "healthai.activity.evaluate_risk"
	ActivityUpdateMemory      = "healthai.activity.update_memory"
	ActivitySendReminder      = "healthai.activity.send_reminder"
	ActivityGenerateReport    = "healthai.activity.generate_periodic_report"
	defaultActivityTimeout    = 5 * time.Minute
	defaultMaximumAttempts    = int32(3)
	defaultBackoffCoefficient = 2.0
)

type workflowRegistrar interface {
	RegisterWorkflowWithOptions(w interface{}, options workflow.RegisterOptions)
}

type ReportAnalysisWorkflowInput struct {
	TraceID    string
	UserID     string
	MaterialID string
}

type ArchiveConfirmWorkflowInput struct {
	TraceID string
	UserID  string
	DraftID string
}

type ArchiveConfirmActivityResult struct {
	UserID         string
	FamilyMemberID string
	HealthRecordID string
}

type RiskEvaluateWorkflowInput struct {
	TraceID        string
	UserID         string
	FamilyMemberID string
	HealthRecordID string
}

type MemoryUpdateWorkflowInput struct {
	TraceID        string
	UserID         string
	FamilyMemberID string
	SourceType     string
	SourceID       string
}

type ReminderWorkflowInput struct {
	TraceID string
	UserID  string
	RuleID  string
}

type PeriodicReportWorkflowInput struct {
	TraceID        string
	UserID         string
	FamilyMemberID string
	PlanID         string
}

func RegisterWorkflows(registry workflowRegistrar) {
	if registry == nil {
		return
	}

	registry.RegisterWorkflowWithOptions(ReportAnalysisWorkflow, workflow.RegisterOptions{Name: WorkflowReportAnalysis})
	registry.RegisterWorkflowWithOptions(ArchiveConfirmWorkflow, workflow.RegisterOptions{Name: WorkflowArchiveConfirm})
	registry.RegisterWorkflowWithOptions(RiskEvaluateWorkflow, workflow.RegisterOptions{Name: WorkflowRiskEvaluate})
	registry.RegisterWorkflowWithOptions(MemoryUpdateWorkflow, workflow.RegisterOptions{Name: WorkflowMemoryUpdate})
	registry.RegisterWorkflowWithOptions(ReminderWorkflow, workflow.RegisterOptions{Name: WorkflowReminder})
	registry.RegisterWorkflowWithOptions(PeriodicReportWorkflow, workflow.RegisterOptions{Name: WorkflowPeriodicReport})
}

func ReportAnalysisWorkflow(ctx workflow.Context, input ReportAnalysisWorkflowInput) error {
	return executeWorkflowActivity(ctx, ActivityAnalyzeReport, input)
}

func ArchiveConfirmWorkflow(ctx workflow.Context, input ArchiveConfirmWorkflowInput) error {
	ctx = workflow.WithActivityOptions(ctx, defaultActivityOptions())
	var result ArchiveConfirmActivityResult
	if err := workflow.ExecuteActivity(ctx, ActivityConfirmArchive, input).Get(ctx, &result); err != nil {
		return err
	}
	if result.HealthRecordID == "" {
		return nil
	}
	riskInput := RiskEvaluateWorkflowInput{
		TraceID:        input.TraceID,
		UserID:         result.UserID,
		FamilyMemberID: result.FamilyMemberID,
		HealthRecordID: result.HealthRecordID,
	}
	if err := workflow.ExecuteActivity(ctx, ActivityEvaluateRisk, riskInput).Get(ctx, nil); err != nil {
		return err
	}
	memoryInput := MemoryUpdateWorkflowInput{
		TraceID:        input.TraceID,
		UserID:         result.UserID,
		FamilyMemberID: result.FamilyMemberID,
		SourceType:     "health_record",
		SourceID:       result.HealthRecordID,
	}
	return workflow.ExecuteActivity(ctx, ActivityUpdateMemory, memoryInput).Get(ctx, nil)
}

func RiskEvaluateWorkflow(ctx workflow.Context, input RiskEvaluateWorkflowInput) error {
	return executeWorkflowActivity(ctx, ActivityEvaluateRisk, input)
}

func MemoryUpdateWorkflow(ctx workflow.Context, input MemoryUpdateWorkflowInput) error {
	return executeWorkflowActivity(ctx, ActivityUpdateMemory, input)
}

func ReminderWorkflow(ctx workflow.Context, input ReminderWorkflowInput) error {
	return executeWorkflowActivity(ctx, ActivitySendReminder, input)
}

func PeriodicReportWorkflow(ctx workflow.Context, input PeriodicReportWorkflowInput) error {
	return executeWorkflowActivity(ctx, ActivityGenerateReport, input)
}

func executeWorkflowActivity(ctx workflow.Context, activityName string, input interface{}) error {
	ctx = workflow.WithActivityOptions(ctx, defaultActivityOptions())

	return workflow.ExecuteActivity(ctx, activityName, input).Get(ctx, nil)
}

func defaultActivityOptions() workflow.ActivityOptions {
	return workflow.ActivityOptions{
		StartToCloseTimeout: defaultActivityTimeout,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    time.Second,
			BackoffCoefficient: defaultBackoffCoefficient,
			MaximumInterval:    time.Minute,
			MaximumAttempts:    defaultMaximumAttempts,
		},
	}
}
