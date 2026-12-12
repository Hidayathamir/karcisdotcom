package repository

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/column"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/table"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"gorm.io/gorm"
)

const (
	FlightSearchSortPrice     = "price"
	FlightSearchSortDuration  = "duration"
	FlightSearchSortDeparture = "departure"
)

func (r *FlightSearchRepositoryImpl) Search(ctx context.Context, db *gorm.DB, rows *entity.FlightScheduleFareList, count *int64, originCode, destinationCode string, date time.Time, cabinClass, sort string, passengers, page, size int) error {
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
