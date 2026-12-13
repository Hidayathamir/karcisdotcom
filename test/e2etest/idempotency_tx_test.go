package e2etest

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/consumergroup"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
)

// produceWithKey publishes one raw record with an explicit idempotency key.
func produceWithKey(t *testing.T, topic string, payload []byte, key string) {
	t.Helper()
	cfg := config.NewConfig()
	client, err := kgo.NewClient(kgo.SeedBrokers(cfg.GetKafkaBootstrapServers()))
	require.NoError(t, err)
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	rec := &kgo.Record{Topic: topic, Value: payload, Headers: []kgo.RecordHeader{{Key: "x-idempotency-key", Value: []byte(key)}}}
	require.NoError(t, client.ProduceSync(ctx, rec).FirstErr())
}

func countEmailDedupeRows(key string) int {
	var c int64
	_ = db.Model(&entity.MessageIdempotency{}).Where("idempotency_key = ? AND consumer_group = ?", key, consumergroup.EmailVerificationSend).Count(&c).Error
	return int(c)
}

func countMailpitTo(to string) int {
	res, err := http.Get(mailpitAPIURL + "/messages")
	if err != nil {
		return 0
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return 0
	}
	resp := mailpitMessagesResponse{}
	if err := json.Unmarshal(body, &resp); err != nil {
		return 0
	}
	n := 0
	for _, m := range resp.Messages {
		for _, rcpt := range m.To {
			if rcpt.Address == to {
				n++
			}
		}
	}
	return n
}

// TestIdempotencyTxPostInsert proves the post-insert contract end-to-end on
// the email consumer group: a failing delivery leaves NO dedupe row (old
// pre-insert lost the mail on redelivery when its delete failed), then a valid
// redelivery under the same key sends and writes exactly one row scoped to
// email.verification.send. Post-insert re-sends on a duplicate delivery
// after success (accepted, stable Message-ID), so this asserts at-least-one
// mail, not exactly-one.
func TestIdempotencyTxPostInsert(t *testing.T) {
	purgeMailpit(t)
	key := uuid.NewString()
	to := "idemtx" + uuid.NewString()[:8] + "@example.com"

	bad, err := json.Marshal(dto.EmailVerificationEvent{UserID: 1, Email: "not-an-email", Name: "Idem", Token: "tok1"})
	require.NoError(t, err)
	produceWithKey(t, "email.verification", bad, key)
	time.Sleep(4 * time.Second)
	require.Equal(t, 0, countEmailDedupeRows(key), "handler error must leave no dedupe row")

	good, err := json.Marshal(dto.EmailVerificationEvent{UserID: 1, Email: to, Name: "Idem", Token: "tok1"})
	require.NoError(t, err)
	produceWithKey(t, "email.verification", good, key)
	require.Eventually(t, func() bool {
		return countEmailDedupeRows(key) == 1 && countMailpitTo(to) >= 1
	}, 30*time.Second, 500*time.Millisecond, "valid redelivery must send mail and write one dedupe row")
}
