package email

import (
	"context"

	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/pkg/logkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/retrykit"
	"github.com/Hidayathamir/karcisdotcom/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ UserEmailSender = &UserEmailSenderMwLogger{}

type UserEmailSenderMwLogger struct {
	Next UserEmailSender
}

func NewUserEmailSenderMwLogger(next UserEmailSender) *UserEmailSenderMwLogger {
	return &UserEmailSenderMwLogger{
		Next: next,
	}
}

func (s *UserEmailSenderMwLogger) SendVerificationEmail(ctx context.Context, req dto.SendVerificationEmailRequest) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.EmailRetry(ctx, func() error {
		return s.Next.SendVerificationEmail(ctx, req)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"to": req.To,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
