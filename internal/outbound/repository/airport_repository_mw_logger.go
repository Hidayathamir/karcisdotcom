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

var _ AirportRepository = &AirportRepositoryMwLogger{}

type AirportRepositoryMwLogger struct {
	Next AirportRepository
}

func NewAirportRepositoryMwLogger(next AirportRepository) *AirportRepositoryMwLogger {
	return &AirportRepositoryMwLogger{
		Next: next,
	}
}

func (r *AirportRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, airport *entity.Airport) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, airport)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"airport": airport,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *AirportRepositoryMwLogger) FindByID(ctx context.Context, db *gorm.DB, airport *entity.Airport, id int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByID(ctx, db, airport, id)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"id":      id,
		"airport": airport,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *AirportRepositoryMwLogger) FindByCode(ctx context.Context, db *gorm.DB, airport *entity.Airport, code string) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByCode(ctx, db, airport, code)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"code":    code,
		"airport": airport,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}

func (r *AirportRepositoryMwLogger) FindAll(ctx context.Context, db *gorm.DB, airports *entity.AirportList) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindAll(ctx, db, airports)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"airports": airports,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
