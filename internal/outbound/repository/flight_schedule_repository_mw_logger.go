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

var _ FlightScheduleRepository = &FlightScheduleRepositoryMwLogger{}

type FlightScheduleRepositoryMwLogger struct {
	Next FlightScheduleRepository
}

func NewFlightScheduleRepositoryMwLogger(next FlightScheduleRepository) *FlightScheduleRepositoryMwLogger {
	return &FlightScheduleRepositoryMwLogger{
		Next: next,
	}
}

func (r *FlightScheduleRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, schedule *entity.FlightSchedule) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, schedule)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"schedule": schedule,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *FlightScheduleRepositoryMwLogger) FindByID(ctx context.Context, db *gorm.DB, schedule *entity.FlightSchedule, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByID(ctx, db, schedule, id)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id":       id,
		"schedule": schedule,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *FlightScheduleRepositoryMwLogger) FindByFlightNumberAndDeparture(ctx context.Context, db *gorm.DB, schedule *entity.FlightSchedule, flightNumber string, departureAt time.Time) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByFlightNumberAndDeparture(ctx, db, schedule, flightNumber, departureAt)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"flight_number": flightNumber,
		"departure_at":  departureAt,
		"schedule":      schedule,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *FlightScheduleRepositoryMwLogger) FindByRoute(ctx context.Context, db *gorm.DB, schedules *entity.FlightScheduleList, originCode, destinationCode string) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByRoute(ctx, db, schedules, originCode, destinationCode)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"origin_code":      originCode,
		"destination_code": destinationCode,
		"schedules":        schedules,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *FlightScheduleRepositoryMwLogger) FindAll(ctx context.Context, db *gorm.DB, schedules *entity.FlightScheduleList) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindAll(ctx, db, schedules)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"schedules": schedules,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
