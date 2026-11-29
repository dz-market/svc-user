package handler

import (
	"context"

	"github.com/dz-market/svc-user/internal/application/profile"
)

type ProfileService interface {
	Create(ctx context.Context, in profile.CreateInput) error
}
