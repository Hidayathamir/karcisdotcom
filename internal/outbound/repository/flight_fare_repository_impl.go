package repository

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/column"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/table"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"gorm.io/gorm"
)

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
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*FlightFareRepositoryImpl).FindFare")
	}
	return nil
}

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
