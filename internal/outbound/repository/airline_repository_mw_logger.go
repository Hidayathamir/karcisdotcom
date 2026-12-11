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

var _ AirlineRepository = &AirlineRepositoryMwLogger{}

type AirlineRepositoryMwLogger struct {
	Next AirlineRepository
}

func NewAirlineRepositoryMwLogger(next AirlineRepository) *AirlineRepositoryMwLogger {
	return &AirlineRepositoryMwLogger{
		Next: next,
	}
}

func (r *AirlineRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, airline *entity.Airline) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, airline)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"airline": airline,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *AirlineRepositoryMwLogger) FindByID(ctx context.Context, db *gorm.DB, airline *entity.Airline, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByID(ctx, db, airline, id)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id":      id,
		"airline": airline,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *AirlineRepositoryMwLogger) FindByCode(ctx context.Context, db *gorm.DB, airline *entity.Airline, code string) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByCode(ctx, db, airline, code)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"code":    code,
		"airline": airline,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *AirlineRepositoryMwLogger) FindAll(ctx context.Context, db *gorm.DB, airlines *entity.AirlineList) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindAll(ctx, db, airlines)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"airlines": airlines,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
