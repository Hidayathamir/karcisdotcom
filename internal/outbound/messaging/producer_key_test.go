package messaging_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/internal/mock"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/messaging"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// captureInsert returns a mock OutboxRepository that records the inserted row
// instead of writing to a database, so tests assert on the outbox contract
// (topic, key, payload) without a live Postgres or Kafka.
func captureInsert(captured **entity.Outbox) *mock.OutboxRepositoryMock {
	return &mock.OutboxRepositoryMock{
		InsertFunc: func(_ context.Context, _ *gorm.DB, outbox *entity.Outbox) error {
			*captured = outbox
			return nil
		},
	}
}

func newProducerConfig(t *testing.T) *config.Config {
	t.Helper()
	cfg := config.NewConfig()
	cfg.Set(config.KafkaProducerEnabled, true)
	require.True(t, cfg.GetKafkaProducerEnabled(), "test config must enable the Kafka producer")
	return cfg
}

func TestEmailProducer_SendVerificationEmail_SetsOutboxKey(t *testing.T) {
	var captured *entity.Outbox
	producer := messaging.NewEmailProducer(newProducerConfig(t), captureInsert(&captured))

	err := producer.SendVerificationEmail(context.Background(), nil, &dto.EmailVerificationEvent{
		UserID: 11,
		Email:  "user@example.com",
		Token:  "tok",
	})
	require.NoError(t, err)
	require.NotNil(t, captured, "outbox row must be inserted")
	// The reason the per-user key is asserted is because verification
	// mails for one user then stay ordered and partitioned.
	assert.Equal(t, "11", captured.Key)
}
