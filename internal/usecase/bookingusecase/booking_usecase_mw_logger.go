package bookingusecase

import (
	"context"
	"time"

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

func (u *BookingUsecaseMwLogger) AddPassengers(ctx context.Context, req dto.AddBookingPassengersRequest) (dto.AddBookingPassengersResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.AddPassengers(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *BookingUsecaseMwLogger) GetETicket(ctx context.Context, userID int64, code string) (dto.GetETicketResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetETicket(ctx, userID, code)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"user_id": userID,
		"code":    code,
		"res":     res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *BookingUsecaseMwLogger) MockPayment(ctx context.Context, req dto.MockPaymentRequest) (dto.MockPaymentResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.MockPayment(ctx, req)
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *BookingUsecaseMwLogger) ListPassengers(ctx context.Context, userID int64, code string) (dto.ListBookingPassengersResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.ListPassengers(ctx, userID, code)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"user_id": userID,
		"code":    code,
		"res":     res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *BookingUsecaseMwLogger) ListOrders(ctx context.Context, req dto.ListOrdersRequest) (dto.ListOrdersResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.ListOrders(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *BookingUsecaseMwLogger) GetOrder(ctx context.Context, userID int64, code string) (dto.GetOrderResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetOrder(ctx, userID, code)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"user_id": userID,
		"code":    code,
		"res":     res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *BookingUsecaseMwLogger) CancelBooking(ctx context.Context, req dto.CancelBookingRequest) (dto.CancelBookingResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.CancelBooking(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *BookingUsecaseMwLogger) ExpireHolds(ctx context.Context, now time.Time, limit int) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	count, err := u.Next.ExpireHolds(ctx, now, limit)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"now":     now,
		"limit":   limit,
		"expired": count,
	}
	logkit.LogMw(ctx, fields, err)

	return count, err
}
