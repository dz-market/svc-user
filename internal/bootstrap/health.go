package bootstrap

import (
	"context"
	"fmt"
	"log/slog"

	grpchealth "github.com/dz-market/platform/grpc/health"
	"github.com/dz-market/platform/resilience/health"

	"github.com/dz-market/svc-user/internal/config"
)

func buildHealth(
	cfg config.Health, pingPostgres func(context.Context) error, log *slog.Logger,
) (*health.Checker, *grpchealth.Server, error) {
	healthSrv := grpchealth.New()

	checker, err := health.New(
		health.Options{
			Period:            cfg.Period,
			Timeout:           cfg.Timeout,
			FailureThreshold:  cfg.FailureThreshold,
			RecoveryThreshold: cfg.RecoveryThreshold,
			OnReadyChange: func(ready bool) {
				healthSrv.SetReady(ready)

				log.Info("service readiness changed", slog.Bool("ready", ready))
			},
		},
	)
	if err != nil {
		return nil, nil, fmt.Errorf("create health checker: %w", err)
	}

	if err := checker.Register("postgres", health.DependencyOptions{}, pingPostgres); err != nil {
		return nil, nil, fmt.Errorf("register postgres health checker: %w", err)
	}

	return checker, healthSrv, nil
}
