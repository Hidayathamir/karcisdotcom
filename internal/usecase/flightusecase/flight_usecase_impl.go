package flightusecase

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/converter"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/validatorkit"
)

const (
	defaultCabinClass = "ECONOMY"
	defaultSort       = dto.FlightSortDeparture
	defaultPassengers = 1
	defaultPage       = 1
	defaultSize       = 20
)

const flightDateLayout = "2006-01-02"

// The reason SearchFlights finds priced schedules for one or two legs. Unknown routes is because
// return an empty page, never an error: the repository matches nothing and
// the usecase only fails on invalid input or a real DB error.
func (u *FlightUsecaseImpl) SearchFlights(ctx context.Context, req dto.FlightSearchRequest) (dto.FlightSearchResponse, error) {
	// The reason Normalize before validating so case-insensitive input (origin=cgk, is because
	// cabin_class=economy, sort=Price) is accepted, not rejected by the
	// uppercase/lowercase enum tags.
	normalized := req
	normalized.Origin = strings.ToUpper(strings.TrimSpace(req.Origin))
	normalized.Destination = strings.ToUpper(strings.TrimSpace(req.Destination))
	normalized.CabinClass = strings.ToUpper(strings.TrimSpace(req.CabinClass))
	normalized.Sort = strings.ToLower(strings.TrimSpace(req.Sort))
	if err := validatorkit.Validate.Struct(&normalized); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.FlightSearchResponse{}, errkit.AddFuncName(err, "flightusecase.(*FlightUsecaseImpl).SearchFlights")
	}
	req = normalized

	origin := req.Origin
	destination := req.Destination
	if origin == destination {
		err := errors.New("origin and destination must differ")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.FlightSearchResponse{}, errkit.AddFuncName(err, "flightusecase.(*FlightUsecaseImpl).SearchFlights")
	}

	departureDate, err := parseFlightDate(req.DepartureDate)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.FlightSearchResponse{}, errkit.AddFuncName(err, "flightusecase.(*FlightUsecaseImpl).SearchFlights")
	}

	var returnDate time.Time
	hasReturn := strings.TrimSpace(req.ReturnDate) != ""
	if hasReturn {
		returnDate, err = parseFlightDate(req.ReturnDate)
		if err != nil {
			err = errkit.SetCode(err, http.StatusBadRequest)
			return dto.FlightSearchResponse{}, errkit.AddFuncName(err, "flightusecase.(*FlightUsecaseImpl).SearchFlights")
		}
		if returnDate.Before(departureDate) {
			err = errors.New("return date must not be before departure date")
			err = errkit.SetCode(err, http.StatusBadRequest)
			return dto.FlightSearchResponse{}, errkit.AddFuncName(err, "flightusecase.(*FlightUsecaseImpl).SearchFlights")
		}
	}

	passengers := req.Passengers
	if passengers == 0 {
		passengers = defaultPassengers
	}
	cabinClass := req.CabinClass
	if cabinClass == "" {
		cabinClass = defaultCabinClass
	}
	sort := req.Sort
	if sort == "" {
		sort = defaultSort
	}
	page := req.Page
	if page == 0 {
		page = defaultPage
	}
	size := req.Size
	if size == 0 {
		size = defaultSize
	}

	flights, total, err := u.searchLeg(ctx, origin, destination, departureDate, cabinClass, sort, passengers, page, size)
	if err != nil {
		return dto.FlightSearchResponse{}, errkit.AddFuncName(err, "flightusecase.(*FlightUsecaseImpl).SearchFlights")
	}

	res := dto.FlightSearchResponse{
		Origin:        origin,
		Destination:   destination,
		DepartureDate: departureDate.Format(flightDateLayout),
		Passengers:    passengers,
		CabinClass:    cabinClass,
		Sort:          sort,
		Flights:       flights,
		Page:          page,
		Size:          size,
		TotalItem:     total,
		TotalPage:     totalPages(total, int64(size)),
	}

	if hasReturn {
		res.ReturnDate = returnDate.Format(flightDateLayout)
		returnFlights, returnTotal, err := u.searchLeg(ctx, destination, origin, returnDate, cabinClass, sort, passengers, page, size)
		if err != nil {
			return dto.FlightSearchResponse{}, errkit.AddFuncName(err, "flightusecase.(*FlightUsecaseImpl).SearchFlights")
		}
		res.ReturnFlights = returnFlights
		res.ReturnTotalItem = &returnTotal
		returnTotalPage := totalPages(returnTotal, int64(size))
		res.ReturnTotalPage = &returnTotalPage
	}

	return res, nil
}

// The reason GetFare returns the fare detail for one schedule. An unknown schedule or is because
// fare is a 404 from the repository; an invalid date, passenger count or
// cabin is a 400. Totals always equal (base+taxes+fees) x passengers.
func (u *FlightUsecaseImpl) GetFare(ctx context.Context, req dto.FlightFareRequest) (dto.FlightFareResponse, error) {
	normalized := req
	normalized.CabinClass = strings.ToUpper(strings.TrimSpace(req.CabinClass))
	if err := validatorkit.Validate.Struct(&normalized); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.FlightFareResponse{}, errkit.AddFuncName(err, "flightusecase.(*FlightUsecaseImpl).GetFare")
	}
	req = normalized

	// The reason Date and departure_date are aliases; both present must name the same is because
	// calendar day (compare parsed dates, so YYYY-MM-DD and an RFC3339
	// timestamp for the same day agree) so a caller never gets a fare for a
	// different day than it asked about.
	dateValue := strings.TrimSpace(req.Date)
	departureValue := strings.TrimSpace(req.DepartureDate)

	hasDate := dateValue != "" || departureValue != ""
	var date time.Time
	if hasDate {
		var parsed time.Time
		var err error
		if dateValue != "" {
			parsed, err = parseFlightDate(dateValue)
			if err != nil {
				err = errkit.SetCode(err, http.StatusBadRequest)
				return dto.FlightFareResponse{}, errkit.AddFuncName(err, "flightusecase.(*FlightUsecaseImpl).GetFare")
			}
		}
		if departureValue != "" {
			other, err := parseFlightDate(departureValue)
			if err != nil {
				err = errkit.SetCode(err, http.StatusBadRequest)
				return dto.FlightFareResponse{}, errkit.AddFuncName(err, "flightusecase.(*FlightUsecaseImpl).GetFare")
			}
			if dateValue != "" && !other.Equal(parsed) {
				err := errors.New("date and departure_date must match")
				err = errkit.SetCode(err, http.StatusBadRequest)
				return dto.FlightFareResponse{}, errkit.AddFuncName(err, "flightusecase.(*FlightUsecaseImpl).GetFare")
			}
			parsed = other
		}
		date = parsed
	}

	passengers := req.Passengers
	if passengers == 0 {
		passengers = defaultPassengers
	}
	cabinClass := req.CabinClass
	if cabinClass == "" {
		cabinClass = defaultCabinClass
	}

	row := entity.FlightScheduleFare{}
	err := u.FlightFareRepository.FindFare(ctx, u.DB, &row, req.ScheduleID, date, hasDate, cabinClass)
	if err != nil {
		// The reason The repository already tags a missing fare as 404; anything else is because
		// stays 5xx. Forcing 404 here would mask infra failures.
		return dto.FlightFareResponse{}, errkit.AddFuncName(err, "flightusecase.(*FlightUsecaseImpl).GetFare")
	}

	schedule := entity.FlightSchedule{
		ID:              row.ID,
		AirlineCode:     row.AirlineCode,
		FlightNumber:    row.FlightNumber,
		OriginCode:      row.OriginCode,
		DestinationCode: row.DestinationCode,
		DepartureAt:     row.DepartureAt,
		ArrivalAt:       row.ArrivalAt,
	}
	fare := entity.FareClass{
		ScheduleID:         row.ID,
		CabinClass:         row.CabinClass,
		FareBasisCode:      row.FareBasisCode,
		BasePriceCents:     row.BasePriceCents,
		TaxCents:           row.TaxCents,
		FeeCents:           row.FeeCents,
		BaggageAllowanceKg: row.BaggageAllowanceKg,
		Refundable:         row.Refundable,
		SeatsLeft:          row.SeatsLeft,
	}

	res := dto.FlightFareResponse{}
	if hasDate {
		converter.EntityFlightScheduleAndFareToDtoFlightFareResponse(schedule, fare, passengers, date.Format(flightDateLayout), &res)
	} else {
		converter.EntityFlightScheduleAndFareToDtoFlightFareResponse(schedule, fare, passengers, schedule.DepartureAt.Format(flightDateLayout), &res)
	}
	return res, nil
}

// The reason searchLeg runs one repository search and maps rows to DTOs. An empty is because
// result is a valid empty page, not an error.
func (u *FlightUsecaseImpl) searchLeg(ctx context.Context, origin, destination string, date time.Time, cabinClass, sort string, passengers, page, size int) ([]dto.FlightSearchItem, int64, error) {
	rows := entity.FlightScheduleFareList{}
	var total int64
	err := u.FlightSearchRepository.Search(ctx, u.DB, &rows, &total, origin, destination, date, cabinClass, sort, passengers, page, size)
	if err != nil {
		return nil, 0, errkit.AddFuncName(err, "flightusecase.(*FlightUsecaseImpl).searchLeg")
	}

	items := make([]dto.FlightSearchItem, 0, len(rows))
	for _, row := range rows {
		schedule := entity.FlightSchedule{
			ID:              row.ID,
			AirlineCode:     row.AirlineCode,
			FlightNumber:    row.FlightNumber,
			OriginCode:      row.OriginCode,
			DestinationCode: row.DestinationCode,
			DepartureAt:     row.DepartureAt,
			ArrivalAt:       row.ArrivalAt,
		}
		fare := entity.FareClass{
			ScheduleID:         row.ID,
			CabinClass:         row.CabinClass,
			FareBasisCode:      row.FareBasisCode,
			BasePriceCents:     row.BasePriceCents,
			TaxCents:           row.TaxCents,
			FeeCents:           row.FeeCents,
			BaggageAllowanceKg: row.BaggageAllowanceKg,
			Refundable:         row.Refundable,
			SeatsLeft:          row.SeatsLeft,
		}
		item := dto.FlightSearchItem{}
		converter.EntityFlightScheduleAndFareToDtoFlightSearchItem(schedule, fare, passengers, &item)
		items = append(items, item)
	}
	return items, total, nil
}

func parseFlightDate(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if t, err := time.Parse(flightDateLayout, value); err == nil {
		return t, nil
	}
	// The reason Accept an RFC3339 timestamp and keep its calendar date in its own is because
	// offset, so 2026-12-20T00:30+07 stays on the 20th instead of becoming
	// the 19th in UTC.
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location()), nil
	}
	return time.Time{}, errors.New("date must be YYYY-MM-DD")
}

func totalPages(total int64, size int64) int64 {
	if total == 0 || size <= 0 {
		return 0
	}
	return (total + size - 1) / size
}
