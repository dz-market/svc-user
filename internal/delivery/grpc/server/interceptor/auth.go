package interceptor

import (
	"context"
	"log/slog"
	"uuid"

	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/dz-market/platform/logctx"

	"github.com/dz-market/svc-user/internal/delivery/grpc/identity"
)

var errUnauthenticated = status.Error(codes.Unauthenticated, "unauthenticated")

func Auth() grpc.UnaryServerInterceptor {
	return auth.UnaryServerInterceptor(
		func(ctx context.Context) (context.Context, error) {
			md, _ := metadata.FromIncomingContext(ctx)

			values := md.Get("x-user-id")
			if len(values) != 1 {
				return nil, errUnauthenticated
			}

			userID, err := uuid.Parse(values[0])
			if err != nil || userID == uuid.Nil() {
				return nil, errUnauthenticated
			}

			ctx = identity.WithUserID(ctx, userID)
			ctx = logctx.With(ctx, slog.String("user_id", userID.String()))

			return ctx, nil
		},
	)
}
