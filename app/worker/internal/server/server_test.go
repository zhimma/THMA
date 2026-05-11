package server

import (
	"context"
	"testing"

	"github.com/zhimma/grove/internal/config"
	"github.com/zhimma/grove/internal/healthai/temporalworker"
	"github.com/zhimma/grove/internal/provider"
)

type fakeTemporalRuntime struct {
	startCalled bool
	stopCalled  bool
	startErr    error
}

func (f *fakeTemporalRuntime) Start() error {
	f.startCalled = true
	return f.startErr
}

func (f *fakeTemporalRuntime) Stop() {
	f.stopCalled = true
}

func TestNewServerBuildsTemporalRuntimeWhenEnabled(t *testing.T) {
	originalFactory := newTemporalRuntime
	t.Cleanup(func() {
		newTemporalRuntime = originalFactory
	})

	fakeRuntime := &fakeTemporalRuntime{}
	newTemporalRuntime = func(cfg config.TemporalConfig, activities temporalworker.Activities) (temporalRuntime, error) {
		if !cfg.Enabled {
			t.Fatal("expected temporal config to be enabled")
		}
		if cfg.TaskQueue != "health-ai" {
			t.Fatalf("expected task queue health-ai, got %q", cfg.TaskQueue)
		}
		if activities == nil {
			t.Fatal("expected health activities to be configured")
		}
		return fakeRuntime, nil
	}

	cfg := &config.Config{
		App: config.AppConfig{Name: "grove", Env: "test"},
		Log: config.LogConfig{Level: "error", Path: t.TempDir(), Console: false},
		Temporal: config.TemporalConfig{
			Enabled:   true,
			TaskQueue: "health-ai",
		},
	}

	app, cleanup, err := NewServer(cfg)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	t.Cleanup(cleanup)

	if app.temporal != fakeRuntime {
		t.Fatal("expected temporal runtime to be attached to worker app")
	}
}

func TestWorkerAppStartStartsTemporalRuntime(t *testing.T) {
	fakeRuntime := &fakeTemporalRuntime{}
	app := &WorkerApp{
		provider: &provider.Provider{},
		temporal: fakeRuntime,
	}

	if err := app.Start(); err != nil {
		t.Fatalf("start app: %v", err)
	}
	if !fakeRuntime.startCalled {
		t.Fatal("expected temporal runtime to start")
	}
}

func TestWorkerAppStopStopsTemporalRuntime(t *testing.T) {
	fakeRuntime := &fakeTemporalRuntime{}
	app := &WorkerApp{
		provider: &provider.Provider{},
		temporal: fakeRuntime,
	}

	if err := app.Stop(context.Background()); err != nil {
		t.Fatalf("stop app: %v", err)
	}
	if !fakeRuntime.stopCalled {
		t.Fatal("expected temporal runtime to stop")
	}
}
