package messaging

import (
	"context"

	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/pkg/logkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/retrykit"
	"github.com/Hidayathamir/karcisdotcom/pkg/telemetry"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

var _ NotifProducer = &NotifProducerMwLogger{}

type NotifProducerMwLogger struct {
	Next NotifProducer
}

func NewNotifProducerMwLogger(next NotifProducer) *NotifProducerMwLogger {
	return &NotifProducerMwLogger{
		Next: next,
	}
}

func (p *NotifProducerMwLogger) SendNotif(ctx context.Context, db *gorm.DB, event *dto.NotifEvent) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.MessagingRetry(ctx, func() error {
		return p.Next.SendNotif(ctx, db, event)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"event": event,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
