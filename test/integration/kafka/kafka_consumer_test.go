//go:build integration

package kafka_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kerr"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/kmsg"

	testredpanda "github.com/dz-market/platform/testkit/integration/redpanda"

	"github.com/dz-market/svc-user/internal/delivery/event/kafka/consumer"
	"github.com/dz-market/svc-user/internal/infrastructure/messaging/kafka"
)

func TestKafkaConsumer(t *testing.T) {
	broker := testredpanda.Start(t, testredpanda.Options{})
	producer := newTestProducer(t, broker)

	errHandler := errors.New("handler failed")

	tests := []struct {
		name    string
		wantErr error
	}{
		{name: "success"},
		{name: "error", wantErr: errHandler},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
				defer cancel()

				topic := "consumer" + tt.name
				createTopic(ctx, t, producer, topic)

				record := &kgo.Record{
					Topic: topic,
					Value: []byte("event"),
				}
				require.NoError(t, producer.ProduceSync(ctx, record).FirstErr())

				handler := &testHandler{
					err:  tt.wantErr,
					stop: cancel,
				}

				worker := newTestConsumer(t, broker, topic, topic, handler)
				require.ErrorIs(t, worker.Run(ctx), tt.wantErr)
				require.Equal(t, "event", handler.received)
			},
		)
	}
}

type testHandler struct {
	err      error
	stop     context.CancelFunc
	received string
}

func (h *testHandler) Handle(_ context.Context, msg consumer.Message) error {
	h.received = string(msg.Value)

	if h.err == nil {
		h.stop()

		return nil
	}

	return h.err
}

func newTestProducer(t *testing.T, broker string) *kgo.Client {
	t.Helper()

	client, err := kgo.NewClient(kgo.SeedBrokers(broker))
	require.NoError(t, err)
	t.Cleanup(client.Close)

	return client
}

func createTopic(ctx context.Context, t *testing.T, client *kgo.Client, topic string) {
	t.Helper()

	request := kmsg.NewPtrCreateTopicsRequest()
	request.Topics = []kmsg.CreateTopicsRequestTopic{
		{
			Topic:             topic,
			NumPartitions:     1,
			ReplicationFactor: 1,
		},
	}

	response, err := request.RequestWith(ctx, client)
	require.NoError(t, err)
	require.Len(t, response.Topics, 1)
	require.NoError(t, kerr.ErrorForCode(response.Topics[0].ErrorCode))
}

func newTestConsumer(t *testing.T, broker, topic, group string, handler consumer.Handler) *consumer.Consumer {
	t.Helper()

	log := slog.New(slog.DiscardHandler)

	client, err := kafka.NewConsumerClient(
		kafka.ConsumerOptions{
			Brokers:  []string{broker},
			ClientID: group,
			GroupID:  group,
			Topics:   []string{topic},
			Log:      log,
		},
	)
	require.NoError(t, err)
	t.Cleanup(client.Close)

	return consumer.New(
		consumer.Options{
			Client:        client,
			Handlers:      map[string]consumer.Handler{topic: handler},
			MinRetryDelay: 10 * time.Millisecond,
			MaxRetryDelay: 40 * time.Millisecond,
			CommitTimeout: 3 * time.Second,
			BatchTimeout:  5 * time.Second,
			Log:           log,
		},
	)
}
