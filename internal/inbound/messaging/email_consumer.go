package messaging

import (
	"context"
	"encoding/json"

	"github.com/Hidayathamir/karcisdotcom/internal/converter"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/email"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/logkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/telemetry"
	"github.com/twmb/franz-go/pkg/kgo"
)

type EmailConsumer struct {
	EmailSender email.Sender
}

func NewEmailConsumer(emailSender email.Sender) *EmailConsumer {
	return &EmailConsumer{
		EmailSender: emailSender,
	}
}

func (c *EmailConsumer) SendVerificationEmail(ctx context.Context, record *kgo.Record) error {
	ctx, span := telemetry.StartConsumer(ctx, record)
	defer span.End()

	event := dto.EmailVerificationEvent{}
	err := json.Unmarshal(record.Value, &event)
	if err != nil {
		logkit.Logger.WithContext(ctx).WithError(err).Error()
		return errkit.AddFuncName(errkit.WrapNonRetryable(err), "messaging.(*EmailConsumer).SendVerificationEmail")
	}

	req := dto.SendVerificationEmailRequest{}
	converter.DtoEmailVerificationEventToDtoSendVerificationEmailRequest(event, &req)

	err = c.EmailSender.SendVerificationEmail(ctx, req)
	if err != nil {
		logkit.Logger.WithContext(ctx).WithError(err).Error()
		return errkit.AddFuncName(err, "messaging.(*EmailConsumer).SendVerificationEmail")
	}

	return nil
}
