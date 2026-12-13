package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/logkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/retrykit"
	"github.com/Hidayathamir/karcisdotcom/pkg/telemetry"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

var _ BookingRepository = &BookingRepositoryMwLogger{}

type BookingRepositoryMwLogger struct {
	Next BookingRepository
}

func NewBookingRepositoryMwLogger(next BookingRepository) *BookingRepositoryMwLogger {
	return &BookingRepositoryMwLogger{
		Next: next,
	}
}

func (r *BookingRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, booking)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"booking": booking,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *BookingRepositoryMwLogger) Update(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Update(ctx, db, booking)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"booking": booking,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *BookingRepositoryMwLogger) FindByCodeAndUserID(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByCodeAndUserID(ctx, db, booking, code, userID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"code":    code,
		"user_id": userID,
		"booking": booking,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *BookingRepositoryMwLogger) FindByCodeAndUserIDForUpdate(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByCodeAndUserIDForUpdate(ctx, db, booking, code, userID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"code":    code,
		"user_id": userID,
		"booking": booking,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *BookingRepositoryMwLogger) FindByCode(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByCode(ctx, db, booking, code)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"code":    code,
		"booking": booking,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *BookingRepositoryMwLogger) ListByUserID(ctx context.Context, db *gorm.DB, rows *entity.BookingList, count *int64, userID int64, status string, page, size int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.ListByUserID(ctx, db, rows, count, userID, status, page, size)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"user_id": userID,
		"status":  status,
		"page":    page,
		"size":    size,
		"rows":    rows,
		"count":   count,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *BookingRepositoryMwLogger) ListExpiredPendingHolds(ctx context.Context, db *gorm.DB, rows *entity.BookingList, now time.Time, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.ListExpiredPendingHolds(ctx, db, rows, now, limit)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"now":   now,
		"limit": limit,
		"rows":  rows,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *BookingRepositoryMwLogger) ExpirePendingHold(ctx context.Context, db *gorm.DB, bookingID int64, now time.Time) (bool, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	expired, err := retrykit.DBRetryWithData(ctx, func() (bool, error) {
		return r.Next.ExpirePendingHold(ctx, db, bookingID, now)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"booking_id": bookingID,
		"now":        now,
		"expired":    expired,
	}
	logkit.LogMw(ctx, fields, err)

	return expired, err
}
