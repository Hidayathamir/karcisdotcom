package repository

import (
	"context"

	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/logkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/retrykit"
	"github.com/Hidayathamir/karcisdotcom/pkg/telemetry"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

var _ BookingPassengerRepository = &BookingPassengerRepositoryMwLogger{}

type BookingPassengerRepositoryMwLogger struct {
	Next BookingPassengerRepository
}

func NewBookingPassengerRepositoryMwLogger(next BookingPassengerRepository) *BookingPassengerRepositoryMwLogger {
	return &BookingPassengerRepositoryMwLogger{
		Next: next,
	}
}

func (r *BookingPassengerRepositoryMwLogger) CreateBatch(ctx context.Context, db *gorm.DB, passengers *entity.BookingPassengerList) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.CreateBatch(ctx, db, passengers)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"passengers": passengers,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *BookingPassengerRepositoryMwLogger) ListByBookingID(ctx context.Context, db *gorm.DB, rows *entity.BookingPassengerList, bookingID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.ListByBookingID(ctx, db, rows, bookingID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"booking_id": bookingID,
		"rows":       rows,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *BookingPassengerRepositoryMwLogger) CountByBookingID(ctx context.Context, db *gorm.DB, count *int64, bookingID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.CountByBookingID(ctx, db, count, bookingID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"booking_id": bookingID,
		"count":      count,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
