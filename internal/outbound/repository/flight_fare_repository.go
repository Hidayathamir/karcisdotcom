package repository

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/column"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/table"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryFlightFare.go -pkg=mock . FlightFareRepository

// FlightFareRepository loads one priced schedule for the fare-detail API.
// Split from FlightSearchRepository so the detail lookup stays in one place.
type FlightFareRepository interface {
	FindFare(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID int64, date time.Time, hasDate bool, cabinClass string) error
	FindFareByID(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID, fareClassID int64) error
}

var _ FlightFareRepository = &FlightFareRepositoryImpl{}

type FlightFareRepositoryImpl struct {
	Cfg *config.Config
}

func NewFlightFareRepository(cfg *config.Config) *FlightFareRepositoryImpl {
	return &FlightFareRepositoryImpl{
		Cfg: cfg,
	}
}

// FindFare returns the cheapest fare for scheduleID in cabinClass, optionally
// restricted to the calendar day of date. It never filters on seats_left:
// the detail view must report a sold-out fare instead of hiding it. Only a
// missing schedule or fare is tagged 404; other errors propagate as 5xx.
func (r *FlightFareRepositoryImpl) FindFare(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID int64, date time.Time, hasDate bool, cabinClass string) error {
	schedules := table.FlightSchedule
	fares := table.FareClass

	tx := db.WithContext(ctx).Table(schedules).
		Joins("JOIN "+fares+" ON "+fares+"."+column.ScheduleID.Str()+" = "+schedules+"."+column.ID.Str()).
		Where(schedules+"."+column.ID.Str()+" = ?", scheduleID).
		Where(fares+"."+column.CabinClass.Str()+" = ?", cabinClass).
		Where(schedules + "." + column.DeletedAt.Str() + " IS NULL").
		Where(fares + "." + column.DeletedAt.Str() + " IS NULL")

	if hasDate {
		// Keep the caller's offset, so an RFC3339 date matches that local
		// calendar day (same window as the search repository).
		from := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
		to := from.AddDate(0, 0, 1)
		tx = tx.Where(schedules+"."+column.DepartureAt.Str()+" >= ?", from).
			Where(schedules+"."+column.DepartureAt.Str()+" < ?", to)
	}

	order := fares + "." + column.BasePriceCents.Str() + " + " + fares + "." + column.TaxCents.Str() + " + " + fares + "." + column.FeeCents.Str() + ", " + fares + "." + column.ID.Str()
	err := tx.Select(searchSelectColumns()).
		Order(order).
		Take(fare).Error
	if err != nil {
		// Only a missing row is a 404; infra errors stay 5xx so the caller
		// can tell "no such fare" from "database down".
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*FlightFareRepositoryImpl).FindFare")
	}
	return nil
}

// FindFareByID returns the exact fare row fareClassID for scheduleID. A fare
// that belongs to a different schedule is a 404, not a silent mismatch, so a
// booking can never snapshot a price from another flight.
func (r *FlightFareRepositoryImpl) FindFareByID(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID, fareClassID int64) error {
	schedules := table.FlightSchedule
	fares := table.FareClass

	err := db.WithContext(ctx).Table(schedules).
		Joins("JOIN "+fares+" ON "+fares+"."+column.ScheduleID.Str()+" = "+schedules+"."+column.ID.Str()).
		Where(schedules+"."+column.ID.Str()+" = ?", scheduleID).
		Where(fares+"."+column.ID.Str()+" = ?", fareClassID).
		Where(schedules + "." + column.DeletedAt.Str() + " IS NULL").
		Where(fares + "." + column.DeletedAt.Str() + " IS NULL").
		Select(searchSelectColumns()).
		Take(fare).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*FlightFareRepositoryImpl).FindFareByID")
	}
	return nil
}
