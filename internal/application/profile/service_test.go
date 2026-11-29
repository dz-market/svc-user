package profile_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	profileapp "github.com/dz-market/svc-user/internal/application/profile"
	"github.com/dz-market/svc-user/internal/application/profile/mocks"
	"github.com/dz-market/svc-user/internal/domain/profile"
)

func TestCreate(t *testing.T) {
	t.Parallel()

	input := profileapp.CreateInput{
		UserID:       uuid.New(),
		RegisteredAt: time.Now(),
	}
	wantProfile := profile.Profile{
		UserID:    input.UserID,
		CreatedAt: input.RegisteredAt,
	}

	tests := []struct {
		name    string
		wantErr error
	}{
		{name: "success"},
		{name: "repository error", wantErr: context.DeadlineExceeded},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				t.Parallel()

				repo := mocks.NewMockRepository(t)
				repo.EXPECT().
					Create(mock.Anything, wantProfile).
					Return(tt.wantErr)

				svc := profileapp.NewService(profileapp.Options{Repo: repo})
				err := svc.Create(t.Context(), input)

				if tt.wantErr != nil {
					require.ErrorIs(t, err, tt.wantErr)

					return
				}

				require.NoError(t, err)
			},
		)
	}
}

func TestByUserID(t *testing.T) {
	t.Parallel()

	savedProfile := profile.Profile{
		UserID:    uuid.New(),
		CreatedAt: time.Now(),
	}

	tests := []struct {
		name        string
		wantProfile profile.Profile
		wantErr     error
	}{
		{name: "success", wantProfile: savedProfile},
		{name: "not found", wantErr: profile.ErrNotFound},
		{name: "repository error", wantErr: context.DeadlineExceeded},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				t.Parallel()

				repo := mocks.NewMockRepository(t)
				repo.EXPECT().
					ByUserID(mock.Anything, savedProfile.UserID).
					Return(tt.wantProfile, tt.wantErr)

				svc := profileapp.NewService(profileapp.Options{Repo: repo})
				gotProfile, err := svc.ByUserID(t.Context(), savedProfile.UserID)

				if tt.wantErr != nil {
					require.ErrorIs(t, err, tt.wantErr)

					return
				}

				require.NoError(t, err)
				require.Equal(t, tt.wantProfile, gotProfile)
			},
		)
	}
}
