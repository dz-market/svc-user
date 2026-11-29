package handler

import (
	"context"
	"uuid"

	"github.com/dz-market/svc-user/internal/domain/profile"
)

type ProfileService interface {
	ByUserID(ctx context.Context, userID uuid.UUID) (profile.Profile, error)
}
