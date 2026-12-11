package repository

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/column"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/table"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryFlightSearch.go -pkg=mock . FlightSearchRepository

// Sort values accepted by Search. The usecase validates against the same
// set (dto.FlightSort*); keep the two in sync.
const (
	FlightSearchSortPrice     = "price"
	FlightSearchSortDuration  = "duration"
	FlightSearchSortDeparture = "departure"
)

// FlightSearchRepository prices schedules for one route/date/cabin in a
// single join. It is split from FlightScheduleRepository/FareClassRepository
// so this layer's generated search query stays in one place.
type FlightSearchRepository interface {
	Search(ctx context.Context, db *gorm.DB, rows *entity.FlightScheduleFareList, count *int64, originCode, destinationCode string, date time.Time, cabinClass, sort string, passengers, page, size int) error
}

var _ FlightSearchRepository = &FlightSearchRepositoryImpl{}

type FlightSearchRepositoryImpl struct {
	Cfg *config.Config
}

func NewFlightSearchRepository(cfg *config.Config) *FlightSearchRepositoryImpl {
	return &FlightSearchRepositoryImpl{
		Cfg: cfg,
	}
}

// Search returns one page of priced schedules departing on the calendar date
// plus the unpaged total. The window keeps the offset carried by date, so an
// RFC3339 date with an offset matches that local calendar day; a plain
// YYYY-MM-DD date parses as UTC and its window is the UTC day (with no
// airport-timezone data, departures before 07:00 at +07 fall on the prior
// UTC day — accepted mock limitation, seeded flights depart >= 07:15 local).
// An unknown route simply matches nothing —
// the caller must not turn an empty result into an error. sort is one of
// price|duration|departure; the ORDER BY fragment is built from column
// constants, never from raw input.
func (r *FlightSearchRepositoryImpl) Search(ctx context.Context, db *gorm.DB, rows *entity.FlightScheduleFareList, count *int64, originCode, destinationCode string, date time.Time, cabinClass, sort string, passengers, page, size int) error {
	// Keep the caller's offset: [from, to) is that local calendar day.
	from := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	to := from.AddDate(0, 0, 1)

	order, err := searchOrder(sort)
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*FlightSearchRepositoryImpl).Search")
	}

	schedules := table.FlightSchedule
	fares := table.FareClass

	tx := db.WithContext(ctx).Table(schedules).
		Joins("JOIN "+fares+" ON "+fares+"."+column.ScheduleID.Str()+" = "+schedules+"."+column.ID.Str()).
		Where(schedules+"."+column.OriginCode.Str()+" = ?", originCode).
		Where(schedules+"."+column.DestinationCode.Str()+" = ?", destinationCode).
		Where(schedules+"."+column.DepartureAt.Str()+" >= ?", from).
		Where(schedules+"."+column.DepartureAt.Str()+" < ?", to).
		Where(fares+"."+column.CabinClass.Str()+" = ?", cabinClass).
		// A fare that cannot seat the whole party is not offered.
		Where(fares+"."+column.SeatsLeft.Str()+" >= ?", passengers).
		Where(schedules + "." + column.DeletedAt.Str() + " IS NULL").
		Where(fares + "." + column.DeletedAt.Str() + " IS NULL")

	err = tx.Count(count).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*FlightSearchRepositoryImpl).Search")
	}

	offset := (page - 1) * size
	err = tx.Select(searchSelectColumns()).
		Order(order).
		Limit(size).
		Offset(offset).
		Find(rows).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*FlightSearchRepositoryImpl).Search")
	}
	return nil
}

func searchOrder(sort string) (string, error) {
	schedules := table.FlightSchedule
	fares := table.FareClass
	// Every order ends with departure, then id, so equal keys (e.g. equal
	// prices) page deterministically instead of skipping/duplicating rows.
	tieBreak := ", " + schedules + "." + column.DepartureAt.Str() + ", " + schedules + "." + column.ID.Str()
	switch sort {
	case FlightSearchSortPrice:
		return fares + "." + column.BasePriceCents.Str() + " + " + fares + "." + column.TaxCents.Str() + " + " + fares + "." + column.FeeCents.Str() + tieBreak, nil
	case FlightSearchSortDuration:
		return schedules + "." + column.ArrivalAt.Str() + " - " + schedules + "." + column.DepartureAt.Str() + tieBreak, nil
	case FlightSearchSortDeparture, "":
		return schedules + "." + column.DepartureAt.Str() + ", " + schedules + "." + column.ID.Str(), nil
	default:
		err := errors.New("invalid sort: " + sort)
		err = errkit.SetCode(err, http.StatusBadRequest)
		return "", err
	}
}

func searchSelectColumns() string {
	schedules := table.FlightSchedule
	fares := table.FareClass
	cols := []string{
		schedules + "." + column.ID.Str(),
		fares + "." + column.ID.Str() + " AS " + column.FareClassID.Str(),
		schedules + "." + column.AirlineCode.Str(),
		schedules + "." + column.FlightNumber.Str(),
		schedules + "." + column.OriginCode.Str(),
		schedules + "." + column.DestinationCode.Str(),
		schedules + "." + column.DepartureAt.Str(),
		schedules + "." + column.ArrivalAt.Str(),
		fares + "." + column.CabinClass.Str(),
		fares + "." + column.FareBasisCode.Str(),
		fares + "." + column.BasePriceCents.Str(),
		fares + "." + column.TaxCents.Str(),
		fares + "." + column.FeeCents.Str(),
		fares + "." + column.BaggageAllowanceKg.Str(),
		fares + "." + column.Refundable.Str(),
		fares + "." + column.SeatsLeft.Str(),
	}
	return strings.Join(cols, ", ")
}
