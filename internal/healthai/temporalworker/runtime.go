package temporalworker

import (
	"fmt"
	"strings"
	"sync"

	"go.temporal.io/sdk/client"
	sdkworker "go.temporal.io/sdk/worker"

	"github.com/zhimma/grove/internal/config"
)

type runtimeClient interface {
	Close()
}

type runtimeWorker interface {
	Start() error
	Stop()
}

type clientDialer func(client.Options) (client.Client, error)
type workerBuilder func(client.Client, string, sdkworker.Options) sdkworker.Worker

type runtimeOptions struct {
	dialClient  clientDialer
	buildWorker workerBuilder
}

type RuntimeOption func(*runtimeOptions)

type Runtime struct {
	client runtimeClient
	worker runtimeWorker
	stop   sync.Once
}

func WithClientDialer(dialer clientDialer) RuntimeOption {
	return func(opts *runtimeOptions) {
		if dialer != nil {
			opts.dialClient = dialer
		}
	}
}

func WithWorkerBuilder(builder workerBuilder) RuntimeOption {
	return func(opts *runtimeOptions) {
		if builder != nil {
			opts.buildWorker = builder
		}
	}
}

func NewRuntime(cfg config.TemporalConfig, adapter Activities, opts ...RuntimeOption) (*Runtime, error) {
	if !cfg.Enabled {
		return nil, nil
	}

	cfg = normalizeTemporalConfig(cfg)
	if strings.TrimSpace(cfg.TaskQueue) == "" {
		return nil, fmt.Errorf("temporal task_queue is required when enabled")
	}

	options := runtimeOptions{
		dialClient: client.Dial,
		buildWorker: func(c client.Client, taskQueue string, workerOptions sdkworker.Options) sdkworker.Worker {
			return sdkworker.New(c, taskQueue, workerOptions)
		},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&options)
		}
	}

	temporalClient, err := options.dialClient(client.Options{
		HostPort:  cfg.HostPort,
		Namespace: cfg.Namespace,
		Identity:  cfg.Identity,
	})
	if err != nil {
		return nil, fmt.Errorf("dial temporal client: %w", err)
	}

	temporalWorker := options.buildWorker(temporalClient, cfg.TaskQueue, sdkworker.Options{
		Identity: cfg.Identity,
	})
	RegisterWorkflows(temporalWorker)
	RegisterActivities(temporalWorker, adapter)

	return &Runtime{
		client: temporalClient,
		worker: temporalWorker,
	}, nil
}

func (r *Runtime) Start() error {
	if r == nil || r.worker == nil {
		return nil
	}
	return r.worker.Start()
}

func (r *Runtime) Stop() {
	if r == nil {
		return
	}
	r.stop.Do(func() {
		if r.worker != nil {
			r.worker.Stop()
		}
		if r.client != nil {
			r.client.Close()
		}
	})
}

func normalizeTemporalConfig(cfg config.TemporalConfig) config.TemporalConfig {
	if strings.TrimSpace(cfg.HostPort) == "" {
		cfg.HostPort = client.DefaultHostPort
	}
	if strings.TrimSpace(cfg.Namespace) == "" {
		cfg.Namespace = client.DefaultNamespace
	}
	if strings.TrimSpace(cfg.Identity) == "" {
		cfg.Identity = "grove-worker"
	}
	return cfg
}
