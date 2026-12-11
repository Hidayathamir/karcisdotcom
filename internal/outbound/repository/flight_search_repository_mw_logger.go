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

var _ FlightSearchRepository = &FlightSearchRepositoryMwLogger{}

type FlightSearchRepositoryMwLogger struct {
	Next FlightSearchRepository
}

func NewFlightSearchRepositoryMwLogger(next FlightSearchRepository) *FlightSearchRepositoryMwLogger {
	return &FlightSearchRepositoryMwLogger{
		Next: next,
	}
}

func (r *FlightSearchRepositoryMwLogger) Search(ctx context.Context, db *gorm.DB, rows *entity.FlightScheduleFareList, count *int64, originCode, destinationCode string, date time.Time, cabinClass, sort string, passengers, page, size int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Search(ctx, db, rows, count, originCode, destinationCode, date, cabinClass, sort, passengers, page, size)
	})
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"origin_code":      originCode,
		"destination_code": destinationCode,
		"date":             date,
		"cabin_class":      cabinClass,
		"sort":             sort,
		"passengers":       passengers,
		"page":             page,
		"size":             size,
		"rows":             rows,
		"count":            count,
	}
	logkit.LogMw(ctx, fields, err)

	return err
}
