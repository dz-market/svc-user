package profile

import (
	"context"
	"time"
	"uuid"

	"github.com/dz-market/svc-user/internal/domain/profile"
)

type Options struct {
	Repo Repository
}

type Service struct {
	repo Repository
}

func NewService(opts Options) *Service {
	return &Service{
		repo: opts.Repo,
	}
}

type CreateInput struct {
	UserID       uuid.UUID
	RegisteredAt time.Time
}

func (s *Service) Create(ctx context.Context, in CreateInput) error {
	return s.repo.Create(
		ctx, profile.Profile{
			UserID:    in.UserID,
			CreatedAt: in.RegisteredAt,
		},
	)
}

func (s *Service) ByUserID(ctx context.Context, userID uuid.UUID) (profile.Profile, error) {
	p, err := s.repo.ByUserID(ctx, userID)
	if err != nil {
		return profile.Profile{}, err
	}

	return p, nil
}
