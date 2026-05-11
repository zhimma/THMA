package temporalworker

import (
	"context"
	"testing"

	"github.com/nexus-rpc/sdk-go/nexus"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/mocks"
	"go.temporal.io/sdk/testsuite"
	sdkworker "go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"

	"github.com/zhimma/grove/internal/config"
)

type registrationRecorder struct {
	workflowNames []string
	activityNames []string
}

func (r *registrationRecorder) RegisterWorkflowWithOptions(_ interface{}, options workflow.RegisterOptions) {
	r.workflowNames = append(r.workflowNames, options.Name)
}

func (r *registrationRecorder) RegisterActivityWithOptions(_ interface{}, options activity.RegisterOptions) {
	r.activityNames = append(r.activityNames, options.Name)
}

type workflowExecutionRecorder struct {
	calls         []string
	last          interface{}
	confirmResult ArchiveConfirmActivityResult
}

func (r *workflowExecutionRecorder) AnalyzeReport(_ context.Context, input ReportAnalysisWorkflowInput) error {
	r.calls = append(r.calls, ActivityAnalyzeReport)
	r.last = input
	return nil
}

func (r *workflowExecutionRecorder) ConfirmArchive(_ context.Context, input ArchiveConfirmWorkflowInput) (ArchiveConfirmActivityResult, error) {
	r.calls = append(r.calls, ActivityConfirmArchive)
	r.last = input
	return r.confirmResult, nil
}

func (r *workflowExecutionRecorder) EvaluateRisk(_ context.Context, input RiskEvaluateWorkflowInput) error {
	r.calls = append(r.calls, ActivityEvaluateRisk)
	r.last = input
	return nil
}

func (r *workflowExecutionRecorder) UpdateMemory(_ context.Context, input MemoryUpdateWorkflowInput) error {
	r.calls = append(r.calls, ActivityUpdateMemory)
	r.last = input
	return nil
}

func (r *workflowExecutionRecorder) SendReminder(_ context.Context, input ReminderWorkflowInput) error {
	r.calls = append(r.calls, ActivitySendReminder)
	r.last = input
	return nil
}

func (r *workflowExecutionRecorder) GeneratePeriodicReport(_ context.Context, input PeriodicReportWorkflowInput) error {
	r.calls = append(r.calls, ActivityGenerateReport)
	r.last = input
	return nil
}

type runtimeWorkerRecorder struct {
	registrationRecorder
	startCalled bool
	stopCalled  bool
}

func (r *runtimeWorkerRecorder) RegisterWorkflow(interface{}) {}

func (r *runtimeWorkerRecorder) RegisterActivity(interface{}) {}

func (r *runtimeWorkerRecorder) RegisterNexusService(*nexus.Service) {}

func (r *runtimeWorkerRecorder) Start() error {
	r.startCalled = true
	return nil
}

func (r *runtimeWorkerRecorder) Run(<-chan interface{}) error {
	return nil
}

func (r *runtimeWorkerRecorder) Stop() {
	r.stopCalled = true
}

func TestRegisterWorkflowsAndActivities(t *testing.T) {
	recorder := &registrationRecorder{}

	RegisterWorkflows(recorder)
	RegisterActivities(recorder, nil)

	require.ElementsMatch(t, []string{
		WorkflowReportAnalysis,
		WorkflowArchiveConfirm,
		WorkflowRiskEvaluate,
		WorkflowMemoryUpdate,
		WorkflowReminder,
		WorkflowPeriodicReport,
	}, recorder.workflowNames)
	require.ElementsMatch(t, []string{
		ActivityAnalyzeReport,
		ActivityConfirmArchive,
		ActivityEvaluateRisk,
		ActivityUpdateMemory,
		ActivitySendReminder,
		ActivityGenerateReport,
	}, recorder.activityNames)
}

func TestWorkflowsExecuteExpectedActivities(t *testing.T) {
	testCases := []struct {
		name         string
		workflowName string
		input        interface{}
		wantActivity string
	}{
		{
			name:         "report analysis",
			workflowName: WorkflowReportAnalysis,
			input: ReportAnalysisWorkflowInput{
				TraceID:    "trace-1",
				UserID:     "user-1",
				MaterialID: "material-1",
			},
			wantActivity: ActivityAnalyzeReport,
		},
		{
			name:         "archive confirm",
			workflowName: WorkflowArchiveConfirm,
			input: ArchiveConfirmWorkflowInput{
				TraceID: "trace-2",
				UserID:  "user-2",
				DraftID: "draft-1",
			},
			wantActivity: ActivityConfirmArchive,
		},
		{
			name:         "risk evaluate",
			workflowName: WorkflowRiskEvaluate,
			input: RiskEvaluateWorkflowInput{
				TraceID:        "trace-3",
				UserID:         "user-3",
				FamilyMemberID: "member-1",
				HealthRecordID: "record-1",
			},
			wantActivity: ActivityEvaluateRisk,
		},
		{
			name:         "memory update",
			workflowName: WorkflowMemoryUpdate,
			input: MemoryUpdateWorkflowInput{
				TraceID:        "trace-4",
				UserID:         "user-4",
				FamilyMemberID: "member-2",
				SourceType:     "archive_confirmation",
				SourceID:       "source-1",
			},
			wantActivity: ActivityUpdateMemory,
		},
		{
			name:         "reminder",
			workflowName: WorkflowReminder,
			input: ReminderWorkflowInput{
				TraceID: "trace-5",
				UserID:  "user-5",
				RuleID:  "rule-1",
			},
			wantActivity: ActivitySendReminder,
		},
		{
			name:         "periodic report",
			workflowName: WorkflowPeriodicReport,
			input: PeriodicReportWorkflowInput{
				TraceID:        "trace-6",
				UserID:         "user-6",
				FamilyMemberID: "member-3",
				PlanID:         "plan-1",
			},
			wantActivity: ActivityGenerateReport,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var suite testsuite.WorkflowTestSuite
			env := suite.NewTestWorkflowEnvironment()
			recorder := &workflowExecutionRecorder{}

			RegisterWorkflows(env)
			RegisterActivities(env, recorder)

			env.ExecuteWorkflow(tc.workflowName, tc.input)

			require.True(t, env.IsWorkflowCompleted())
			require.NoError(t, env.GetWorkflowError())
			require.Equal(t, []string{tc.wantActivity}, recorder.calls)
			require.Equal(t, tc.input, recorder.last)
		})
	}
}

func TestArchiveConfirmWorkflowChainsRiskAndMemoryWhenRecordCreated(t *testing.T) {
	var suite testsuite.WorkflowTestSuite
	env := suite.NewTestWorkflowEnvironment()
	recorder := &workflowExecutionRecorder{
		confirmResult: ArchiveConfirmActivityResult{
			UserID:         "user-2",
			FamilyMemberID: "member-1",
			HealthRecordID: "record-1",
		},
	}

	RegisterWorkflows(env)
	RegisterActivities(env, recorder)

	env.ExecuteWorkflow(WorkflowArchiveConfirm, ArchiveConfirmWorkflowInput{
		TraceID: "trace-2",
		UserID:  "user-2",
		DraftID: "draft-1",
	})

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())
	require.Equal(t, []string{ActivityConfirmArchive, ActivityEvaluateRisk, ActivityUpdateMemory}, recorder.calls)
	require.Equal(t, MemoryUpdateWorkflowInput{
		TraceID:        "trace-2",
		UserID:         "user-2",
		FamilyMemberID: "member-1",
		SourceType:     "health_record",
		SourceID:       "record-1",
	}, recorder.last)
}

func TestNewRuntimeRequiresTaskQueue(t *testing.T) {
	_, err := NewRuntime(config.TemporalConfig{Enabled: true}, nil)
	require.EqualError(t, err, "temporal task_queue is required when enabled")
}

func TestNewRuntimeRegistersWorkflowsAndActivities(t *testing.T) {
	fakeWorker := &runtimeWorkerRecorder{}

	runtime, err := NewRuntime(
		config.TemporalConfig{
			Enabled:   true,
			TaskQueue: "health-ai",
		},
		nil,
		WithClientDialer(func(client.Options) (client.Client, error) {
			return &mocks.Client{}, nil
		}),
		WithWorkerBuilder(func(client.Client, string, sdkworker.Options) sdkworker.Worker {
			return fakeWorker
		}),
	)
	require.NoError(t, err)
	require.NotNil(t, runtime)
	require.ElementsMatch(t, []string{
		WorkflowReportAnalysis,
		WorkflowArchiveConfirm,
		WorkflowRiskEvaluate,
		WorkflowMemoryUpdate,
		WorkflowReminder,
		WorkflowPeriodicReport,
	}, fakeWorker.workflowNames)
	require.ElementsMatch(t, []string{
		ActivityAnalyzeReport,
		ActivityConfirmArchive,
		ActivityEvaluateRisk,
		ActivityUpdateMemory,
		ActivitySendReminder,
		ActivityGenerateReport,
	}, fakeWorker.activityNames)
}

func TestNormalizeTemporalConfigAppliesDefaults(t *testing.T) {
	cfg := normalizeTemporalConfig(config.TemporalConfig{})

	require.Equal(t, client.DefaultHostPort, cfg.HostPort)
	require.Equal(t, client.DefaultNamespace, cfg.Namespace)
	require.Equal(t, "grove-worker", cfg.Identity)
}
