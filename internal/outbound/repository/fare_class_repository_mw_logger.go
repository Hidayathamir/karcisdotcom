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

var _ FareClassRepository = &FareClassRepositoryMwLogger{}

type FareClassRepositoryMwLogger struct {
	Next FareClassRepository
}

func NewFareClassRepositoryMwLogger(next FareClassRepository) *FareClassRepositoryMwLogger {
	return &FareClassRepositoryMwLogger{
		Next: next,
	}
}

func (r *FareClassRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, fareClass *entity.FareClass) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, fareClass)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"fare_class": fareClass,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *FareClassRepositoryMwLogger) FindByID(ctx context.Context, db *gorm.DB, fareClass *entity.FareClass, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByID(ctx, db, fareClass, id)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id":         id,
		"fare_class": fareClass,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *FareClassRepositoryMwLogger) FindByScheduleID(ctx context.Context, db *gorm.DB, fareClasses *entity.FareClassList, scheduleID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByScheduleID(ctx, db, fareClasses, scheduleID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"schedule_id":  scheduleID,
		"fare_classes": fareClasses,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *FareClassRepositoryMwLogger) FindByScheduleAndCabin(ctx context.Context, db *gorm.DB, fareClass *entity.FareClass, scheduleID int64, cabinClass, fareBasisCode string) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByScheduleAndCabin(ctx, db, fareClass, scheduleID, cabinClass, fareBasisCode)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"schedule_id":     scheduleID,
		"cabin_class":     cabinClass,
		"fare_basis_code": fareBasisCode,
		"fare_class":      fareClass,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *FareClassRepositoryMwLogger) FindAll(ctx context.Context, db *gorm.DB, fareClasses *entity.FareClassList) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindAll(ctx, db, fareClasses)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"fare_classes": fareClasses,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *FareClassRepositoryMwLogger) TryDecrementSeats(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) (bool, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	ok, err := retrykit.DBRetryWithData(ctx, func() (bool, error) {
		return r.Next.TryDecrementSeats(ctx, db, fareClassID, seats)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"fare_class_id": fareClassID,
		"seats":         seats,
		"claimed":       ok,
	}
	logkit.LogMw(ctx, fields, err)

	return ok, err
}

func (r *FareClassRepositoryMwLogger) ReturnSeats(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.ReturnSeats(ctx, db, fareClassID, seats)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"fare_class_id": fareClassID,
		"seats":         seats,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
