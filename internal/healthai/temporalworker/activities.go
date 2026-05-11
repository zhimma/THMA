package temporalworker

import (
	"context"
	"errors"

	"go.temporal.io/sdk/activity"
)

var ErrActivityAdapterNotConfigured = errors.New("temporal activity adapter not configured")

type activityRegistrar interface {
	RegisterActivityWithOptions(a interface{}, options activity.RegisterOptions)
}

type Activities interface {
	AnalyzeReport(ctx context.Context, input ReportAnalysisWorkflowInput) error
	ConfirmArchive(ctx context.Context, input ArchiveConfirmWorkflowInput) (ArchiveConfirmActivityResult, error)
	EvaluateRisk(ctx context.Context, input RiskEvaluateWorkflowInput) error
	UpdateMemory(ctx context.Context, input MemoryUpdateWorkflowInput) error
	SendReminder(ctx context.Context, input ReminderWorkflowInput) error
	GeneratePeriodicReport(ctx context.Context, input PeriodicReportWorkflowInput) error
}

type ActivityHandler struct {
	adapter Activities
}

func NewActivityHandler(adapter Activities) *ActivityHandler {
	if adapter == nil {
		adapter = UnimplementedActivities{}
	}
	return &ActivityHandler{adapter: adapter}
}

func RegisterActivities(registry activityRegistrar, adapter Activities) {
	if registry == nil {
		return
	}

	handler := NewActivityHandler(adapter)
	registry.RegisterActivityWithOptions(handler.AnalyzeReport, activity.RegisterOptions{Name: ActivityAnalyzeReport})
	registry.RegisterActivityWithOptions(handler.ConfirmArchive, activity.RegisterOptions{Name: ActivityConfirmArchive})
	registry.RegisterActivityWithOptions(handler.EvaluateRisk, activity.RegisterOptions{Name: ActivityEvaluateRisk})
	registry.RegisterActivityWithOptions(handler.UpdateMemory, activity.RegisterOptions{Name: ActivityUpdateMemory})
	registry.RegisterActivityWithOptions(handler.SendReminder, activity.RegisterOptions{Name: ActivitySendReminder})
	registry.RegisterActivityWithOptions(handler.GeneratePeriodicReport, activity.RegisterOptions{Name: ActivityGenerateReport})
}

func (h *ActivityHandler) AnalyzeReport(ctx context.Context, input ReportAnalysisWorkflowInput) error {
	return h.adapter.AnalyzeReport(ctx, input)
}

func (h *ActivityHandler) ConfirmArchive(ctx context.Context, input ArchiveConfirmWorkflowInput) (ArchiveConfirmActivityResult, error) {
	return h.adapter.ConfirmArchive(ctx, input)
}

func (h *ActivityHandler) EvaluateRisk(ctx context.Context, input RiskEvaluateWorkflowInput) error {
	return h.adapter.EvaluateRisk(ctx, input)
}

func (h *ActivityHandler) UpdateMemory(ctx context.Context, input MemoryUpdateWorkflowInput) error {
	return h.adapter.UpdateMemory(ctx, input)
}

func (h *ActivityHandler) SendReminder(ctx context.Context, input ReminderWorkflowInput) error {
	return h.adapter.SendReminder(ctx, input)
}

func (h *ActivityHandler) GeneratePeriodicReport(ctx context.Context, input PeriodicReportWorkflowInput) error {
	return h.adapter.GeneratePeriodicReport(ctx, input)
}

type UnimplementedActivities struct{}

func (UnimplementedActivities) AnalyzeReport(context.Context, ReportAnalysisWorkflowInput) error {
	return ErrActivityAdapterNotConfigured
}

func (UnimplementedActivities) ConfirmArchive(context.Context, ArchiveConfirmWorkflowInput) (ArchiveConfirmActivityResult, error) {
	return ArchiveConfirmActivityResult{}, ErrActivityAdapterNotConfigured
}

func (UnimplementedActivities) EvaluateRisk(context.Context, RiskEvaluateWorkflowInput) error {
	return ErrActivityAdapterNotConfigured
}

func (UnimplementedActivities) UpdateMemory(context.Context, MemoryUpdateWorkflowInput) error {
	return ErrActivityAdapterNotConfigured
}

func (UnimplementedActivities) SendReminder(context.Context, ReminderWorkflowInput) error {
	return ErrActivityAdapterNotConfigured
}

func (UnimplementedActivities) GeneratePeriodicReport(context.Context, PeriodicReportWorkflowInput) error {
	return ErrActivityAdapterNotConfigured
}
