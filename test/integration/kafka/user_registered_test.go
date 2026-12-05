//go:build integration

package kafka_test

import (
	"context"
	"log/slog"
	"os"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
	"golang.org/x/sync/errgroup"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	testpostgres "github.com/dz-market/platform/testkit/integration/postgres"
	testredpanda "github.com/dz-market/platform/testkit/integration/redpanda"
	autheventsv1 "github.com/dz-market/protobuf/gen/go/auth/events/v1"

	"github.com/dz-market/svc-user/internal/application/profile"
	"github.com/dz-market/svc-user/internal/delivery/event/kafka/handler"
	"github.com/dz-market/svc-user/internal/infrastructure/persistence/postgres"
)

func TestUserRegistered(t *testing.T) {
	const topic = "auth.user-registered.v1"

	pool := testpostgres.Start(
		t, testpostgres.Options{
			MigrationsDir: os.DirFS("../../../migrations"),
		},
	)
	broker := testredpanda.Start(t, testredpanda.Options{})

	repo := postgres.NewProfileRepository(pool)
	svc := profile.NewService(profile.Options{Repo: repo})
	h := handler.NewUserRegistered(svc, slog.New(slog.DiscardHandler))

	producer := newTestProducer(t, broker)

	userID := uuid.New()
	registeredAt := time.Now().UTC().Truncate(time.Second)

	payload, err := proto.Marshal(
		autheventsv1.UserRegistered_builder{
			EventId:      new(uuid.New().String()),
			UserId:       new(userID.String()),
			RegisteredAt: timestamppb.New(registeredAt),
		}.Build(),
	)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	createTopic(ctx, t, producer, topic)

	record := &kgo.Record{
		Topic: topic,
		Key:   []byte(userID.String()),
		Value: payload,
	}
	require.NoError(t, producer.ProduceSync(ctx, record).FirstErr())

	consumer := newTestConsumer(t, broker, topic, "user-registered", h)

	var worker errgroup.Group

	worker.Go(
		func() error {
			return consumer.Run(ctx)
		},
	)
	t.Cleanup(
		func() {
			require.NoError(t, worker.Wait())
		},
	)

	require.Eventually(
		t, func() bool {
			queryCtx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()

			_, err := repo.ByUserID(queryCtx, userID)

			return err == nil
		}, 15*time.Second, 100*time.Millisecond,
	)

	got, err := repo.ByUserID(ctx, userID)
	require.NoError(t, err)
	require.Equal(t, userID, got.UserID)
	require.Equal(t, registeredAt, got.CreatedAt.UTC())
}
