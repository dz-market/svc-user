//go:build integration

package postgres_test

import (
	"os"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"

	testpostgres "github.com/dz-market/platform/testkit/integration/postgres"

	"github.com/dz-market/svc-user/internal/domain/profile"
	"github.com/dz-market/svc-user/internal/infrastructure/persistence/postgres"
)

func TestProfileRepository(t *testing.T) {
	pool := testpostgres.Start(
		t, testpostgres.Options{
			MigrationsDir: os.DirFS("../../../migrations"),
		},
	)
	repo := postgres.NewProfileRepository(pool)
	createdAt := time.Now().UTC().Truncate(time.Microsecond)

	t.Run(
		"create and find profile by ID", func(t *testing.T) {
			want := profile.Profile{
				UserID:    uuid.New(),
				CreatedAt: createdAt,
			}
			require.NoError(t, repo.Create(t.Context(), want))

			got, err := repo.ByUserID(t.Context(), want.UserID)
			require.NoError(t, err)
			require.Equal(t, want.UserID, got.UserID)
			require.Equal(t, want.CreatedAt, got.CreatedAt.UTC())
		},
	)

	t.Run(
		"not found", func(t *testing.T) {
			_, err := repo.ByUserID(t.Context(), uuid.New())
			require.ErrorIs(t, err, profile.ErrNotFound)
		},
	)

	t.Run(
		"duplicate keeps the original profile", func(t *testing.T) {
			want := profile.Profile{
				UserID:    uuid.New(),
				CreatedAt: createdAt,
			}
			require.NoError(t, repo.Create(t.Context(), want))
			require.NoError(
				t, repo.Create(
					t.Context(), profile.Profile{
						UserID:    want.UserID,
						CreatedAt: want.CreatedAt.Add(time.Hour),
					},
				),
			)

			got, err := repo.ByUserID(t.Context(), want.UserID)
			require.NoError(t, err)
			require.Equal(t, want.CreatedAt, got.CreatedAt.UTC())
		},
	)
}
