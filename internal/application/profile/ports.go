package profile

import (
	"context"
	"uuid"

	"github.com/dz-market/svc-user/internal/domain/profile"
)

type Repository interface {
	Create(ctx context.Context, p profile.Profile) error
	ByUserID(ctx context.Context, userID uuid.UUID) (profile.Profile, error)
}
