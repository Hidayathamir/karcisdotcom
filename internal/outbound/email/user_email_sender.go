package email

import (
	"context"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
)

//go:generate moq -out=../../mock/MockEmailUser.go -pkg=mock . UserEmailSender

type UserEmailSender interface {
	SendVerificationEmail(ctx context.Context, req dto.SendVerificationEmailRequest) error
}

var _ UserEmailSender = &UserEmailSenderImpl{}

type UserEmailSenderImpl struct {
	engine *smtpEngine
}

func NewUserEmailSender(cfg *config.Config) *UserEmailSenderImpl {
	return &UserEmailSenderImpl{
		engine: &smtpEngine{
			Cfg: cfg,
		},
	}
}
