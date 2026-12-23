package bootstrap

import (
	"fmt"
	"log/slog"

	"buf.build/go/protovalidate"

	userv1 "github.com/dz-market/protobuf/gen/go/user/api/v1"

	"github.com/dz-market/svc-user/internal/config"
	"github.com/dz-market/svc-user/internal/delivery/grpc/handler"
	"github.com/dz-market/svc-user/internal/delivery/grpc/server"
)

func buildGRPC(cfg config.Config, profileService handler.ProfileService, ready func() bool, log *slog.Logger) (*server.Server, error) {
	validator, err := protovalidate.New()
	if err != nil {
		return nil, fmt.Errorf("protovalidate: %w", err)
	}

	srv := server.New(
		server.Options{
			Addr:                  cfg.GRPC.Addr,
			Reflection:            cfg.GRPC.Reflection,
			MaxRecvMsgSize:        cfg.GRPC.MaxRecvMsgSize.Bytes(),
			MaxConnectionAge:      cfg.GRPC.Keepalive.MaxConnectionAge,
			MaxConnectionAgeGrace: cfg.GRPC.Keepalive.MaxConnectionAgeGrace,
			ShutdownTimeout:       cfg.GRPC.ShutdownTimeout,
			Ready:                 ready,
			Validator:             validator,
		},
		log,
	)

	userHandler := handler.NewUser(
		handler.Options{
			ProfileService: profileService,
			Log:            log,
		},
	)

	userv1.RegisterUserServiceServer(srv.Registrar(), userHandler)

	return srv, nil
}
