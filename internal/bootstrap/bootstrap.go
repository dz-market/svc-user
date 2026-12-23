package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"os/signal"
	"runtime"
	"slices"
	"syscall"

	pconfig "github.com/dz-market/platform/config"
	ppostgres "github.com/dz-market/platform/database/postgres"
	plogger "github.com/dz-market/platform/logger"

	"github.com/dz-market/svc-user/internal/application/profile"
	"github.com/dz-market/svc-user/internal/config"
	"github.com/dz-market/svc-user/internal/delivery/event/kafka/consumer"
	kafkahandler "github.com/dz-market/svc-user/internal/delivery/event/kafka/handler"
	"github.com/dz-market/svc-user/internal/infrastructure/messaging/kafka"
	"github.com/dz-market/svc-user/internal/infrastructure/persistence/postgres"
)

const userRegisteredTopic = "auth.user-registered.v1"

func Run(ctx context.Context, version string) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := pconfig.Load[config.Config](ctx)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log, err := plogger.New(
		plogger.Options{
			Format: plogger.Format(cfg.Log.Format),
			HandlerOptions: slog.HandlerOptions{
				Level: cfg.Log.Level,
			},
			Service: cfg.ServiceName,
			Version: version,
		},
	)
	if err != nil {
		return fmt.Errorf("create logger: %w", err)
	}

	log.DebugContext(ctx, "configuration loaded")
	log.InfoContext(
		ctx, "service starting",
		slog.String("go_version", runtime.Version()),
		slog.Int("pid", os.Getpid()),
		slog.String("grpc_addr", cfg.GRPC.Addr),
		slog.String("log_level", cfg.Log.Level.String()),
	)

	postgresPool, err := ppostgres.New(
		ctx, ppostgres.Options{
			DSN:                cfg.Postgres.DSN,
			MaxConns:           &cfg.Postgres.MaxConns,
			MinConns:           &cfg.Postgres.MinConns,
			MaxConnLifetime:    &cfg.Postgres.MaxConnLifetime,
			MaxConnIdleTime:    &cfg.Postgres.MaxConnIdleTime,
			HealthCheckPeriod:  &cfg.Postgres.HealthCheckPeriod,
			ConnectTimeout:     &cfg.Postgres.ConnectTimeout,
			ApplicationName:    &cfg.ServiceName,
			InitialPingTimeout: &cfg.Postgres.PingTimeout,
		},
	)
	if err != nil {
		return fmt.Errorf("open postgres pool: %w", err)
	}
	defer postgresPool.Close()

	profileRepo := postgres.NewProfileRepository(postgresPool)

	profileService := profile.NewService(
		profile.Options{
			Repo: profileRepo,
		},
	)

	handlers := map[string]consumer.Handler{
		userRegisteredTopic: kafkahandler.NewUserRegistered(profileService, log),
	}

	kafkaConsumerClient, err := kafka.NewConsumerClient(
		kafka.ConsumerOptions{
			Brokers:  cfg.Kafka.Brokers,
			ClientID: cfg.ServiceName,
			GroupID:  cfg.ServiceName,
			Topics:   slices.Collect(maps.Keys(handlers)),
			Log:      log,
		},
	)
	if err != nil {
		return fmt.Errorf("kafka client: %w", err)
	}
	defer kafkaConsumerClient.Close()

	kafkaConsumer := consumer.New(
		consumer.Options{
			Client:        kafkaConsumerClient,
			Handlers:      handlers,
			MinRetryDelay: cfg.Kafka.Consumer.MinRetryDelay,
			MaxRetryDelay: cfg.Kafka.Consumer.MaxRetryDelay,
			CommitTimeout: cfg.Kafka.Consumer.CommitTimeout,
			BatchTimeout:  cfg.Kafka.Consumer.BatchTimeout,
			Log:           log,
		},
	)

	checker, healthServer, err := buildHealth(cfg.Health, postgresPool.Ping, log)
	if err != nil {
		return err
	}

	grpcSrv, err := buildGRPC(cfg, profileService, checker.Ready, log)
	if err != nil {
		return err
	}

	healthServer.Register(grpcSrv.Registrar())

	application := app{
		grpcServer:    grpcSrv,
		healthServer:  healthServer,
		checker:       checker,
		kafkaConsumer: kafkaConsumer,
		healthTimeout: cfg.Health.Timeout,
		log:           log,
	}

	return application.run(ctx)
}
