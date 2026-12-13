package email

import (
	"context"

	"github.com/Hidayathamir/karcisdotcom/internal/dto"
)

func (s *UserEmailSenderImpl) SendVerificationEmail(ctx context.Context, req dto.SendVerificationEmailRequest) error {
	return s.engine.SendVerificationEmail(ctx, req)
}
