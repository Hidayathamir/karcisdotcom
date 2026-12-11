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

var _ FlightFareRepository = &FlightFareRepositoryMwLogger{}

type FlightFareRepositoryMwLogger struct {
	Next FlightFareRepository
}

func NewFlightFareRepositoryMwLogger(next FlightFareRepository) *FlightFareRepositoryMwLogger {
	return &FlightFareRepositoryMwLogger{
		Next: next,
	}
}

func (r *FlightFareRepositoryMwLogger) FindFare(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID int64, date time.Time, hasDate bool, cabinClass string) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindFare(ctx, db, fare, scheduleID, date, hasDate, cabinClass)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"schedule_id": scheduleID,
		"date":        date,
		"has_date":    hasDate,
		"cabin_class": cabinClass,
		"fare":        fare,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *FlightFareRepositoryMwLogger) FindFareByID(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID, fareClassID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindFareByID(ctx, db, fare, scheduleID, fareClassID)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"schedule_id":   scheduleID,
		"fare_class_id": fareClassID,
		"fare":          fare,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
