package messaging

import (
	"context"

	"github.com/Hidayathamir/karcisdotcom/internal/usecase/idempotencyusecase"
	"github.com/Hidayathamir/karcisdotcom/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/twmb/franz-go/pkg/kgo"
)

func idempotencyKey(record *kgo.Record) string {
	for _, h := range record.Headers {
		if h.Key == "x-idempotency-key" {
			return string(h.Value)
		}
	}
	return ""
}

// IdempotencyHandlerSinglePostInsert wraps an external-effect handler (email):
// handler runs first, then the de-dup row is written. A handler error writes
// no row, so redelivery runs handler again. A crash after the external effect
// but before the row therefore re-sends on redelivery, which is benign: the
// provider send is guarded again by the stable Message-ID. A duplicate row
// (InsertIfNotExists reporting not-new) does not skip handler; the insert is
// a no-op and nil is returned. Insert failure is logged and swallowed, so the
// record still succeeds (fail-open).
func IdempotencyHandlerSinglePostInsert(usecase idempotencyusecase.IdempotencyUsecase, consumerGroup string, handler ConsumerHandlerSingle) ConsumerHandlerSingle {
	return func(ctx context.Context, record *kgo.Record) error {
		key := idempotencyKey(record)
		if key == "" {
			logkit.Logger.WithContext(ctx).Warn("record missing x-idempotency-key, processing without idempotency check")
			return handler(ctx, record)
		}

		if err := handler(ctx, record); err != nil {
			return err
		}

		if _, err := usecase.InsertIfNotExists(ctx, key, consumerGroup, record.Topic, record.Partition, record.Offset); err != nil {
			logkit.Logger.WithContext(ctx).WithError(err).WithFields(logrus.Fields{
				"idempotency_key": key,
				"consumer_group":  consumerGroup,
				"topic":           record.Topic,
				"partition":       record.Partition,
				"offset":          record.Offset,
			}).Error("idempotency insert after handler failed, processing without idempotency")
		}
		return nil
	}
}
