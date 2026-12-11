package bookingusecase

import (
	"context"

	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/pkg/logkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ BookingUsecase = &BookingUsecaseMwLogger{}

type BookingUsecaseMwLogger struct {
	Next BookingUsecase
}

func NewBookingUsecaseMwLogger(next BookingUsecase) *BookingUsecaseMwLogger {
	return &BookingUsecaseMwLogger{
		Next: next,
	}
}

func (u *BookingUsecaseMwLogger) Create(ctx context.Context, req dto.CreateBookingRequest) (dto.CreateBookingResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.Create(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}
