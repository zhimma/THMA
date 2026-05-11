package server

import (
	"context"

	"gorm.io/gorm"

	"github.com/zhimma/grove/app/worker/handler"
	"github.com/zhimma/grove/internal/config"
	"github.com/zhimma/grove/internal/healthai/temporalworker"
	"github.com/zhimma/grove/internal/provider"
	"github.com/zhimma/grove/pkg/logger"
)

type temporalRuntime interface {
	Start() error
	Stop()
}

var newTemporalRuntime = func(cfg config.TemporalConfig, activities temporalworker.Activities) (temporalRuntime, error) {
	return temporalworker.NewRuntime(cfg, activities)
}

type WorkerApp struct {
	provider *provider.Provider
	temporal temporalRuntime
}

func NewServer(cfg *config.Config) (*WorkerApp, func(), error) {
	p, err := provider.New(cfg, "worker", provider.WorkerOptions()...)
	if err != nil {
		return nil, nil, err
	}

	handler.RegisterDefaultJobs(p.JobServer)
	temporalRuntime, err := newTemporalRuntime(cfg.Temporal, newHealthActivities(defaultDB(p), p.Storage, p.ModelGateway, p.Config))
	if err != nil {
		_ = p.Close()
		return nil, nil, err
	}

	return &WorkerApp{
			provider: p,
			temporal: temporalRuntime,
		}, func() {
			if temporalRuntime != nil {
				temporalRuntime.Stop()
			}
			_ = p.Close()
		}, nil
}

func defaultDB(p *provider.Provider) *gorm.DB {
	if p == nil || p.DB == nil {
		return nil
	}
	return p.DB.Default()
}

func (a *WorkerApp) Start() error {
	started := false
	if a.provider.JobServer == nil {
		logger.Warn().Msg("任务服务未启用")
	} else {
		go func() {
			if err := a.provider.JobServer.Run(); err != nil {
				logger.Fatal().Err(err).Msg("工作进程异常停止")
			}
		}()
		started = true
	}

	if a.temporal != nil {
		if err := a.temporal.Start(); err != nil {
			return err
		}
		started = true
	} else {
		logger.Warn().Msg("Temporal worker 未启用")
	}

	if !started {
		logger.Warn().Msg("没有可启动的 worker 组件")
		return nil
	}
	logger.Info().Msg("工作进程已启动")
	return nil
}

func (a *WorkerApp) Stop(_ context.Context) error {
	if a.temporal != nil {
		a.temporal.Stop()
	}
	if a.provider != nil {
		return a.provider.Close()
	}
	return nil
}
