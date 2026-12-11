package flightusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func sampleRows() entity.FlightScheduleFareList {
	dep := time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)
	return entity.FlightScheduleFareList{
		{
			ID: 1, AirlineCode: "GA", FlightNumber: "GA401", OriginCode: "CGK", DestinationCode: "DPS",
			DepartureAt: dep, ArrivalAt: dep.Add(3 * time.Hour),
			CabinClass: "ECONOMY", FareBasisCode: "Y",
			BasePriceCents: 850000, TaxCents: 120000, FeeCents: 35000,
			BaggageAllowanceKg: 20, Refundable: true, SeatsLeft: 42,
		},
	}
}

func TestSearchFlights_OneWay(t *testing.T) {
	u, repo := newFlightSearchUsecase(t)
	stubSearch(repo, sampleRows(), 1)

	res, err := u.SearchFlights(context.Background(), dto.FlightSearchRequest{
		Origin: "CGK", Destination: "DPS", DepartureDate: "2026-12-20", Passengers: 2,
	})
	require.NoError(t, err)
	require.Len(t, res.Flights, 1)
	assert.Equal(t, "GA401", res.Flights[0].FlightNumber)
	assert.Equal(t, int64(1005000), res.Flights[0].PriceCents)
	assert.Equal(t, int64(2010000), res.Flights[0].TotalPriceCents)
	assert.Equal(t, int64(180), res.Flights[0].DurationMinutes)
	assert.Equal(t, "ECONOMY", res.CabinClass)
	assert.Equal(t, int64(1), res.TotalItem)
	assert.Equal(t, int64(1), res.TotalPage)
	assert.Empty(t, res.ReturnFlights)
}

func TestSearchFlights_UnknownRouteReturnsEmpty(t *testing.T) {
	u, repo := newFlightSearchUsecase(t)
	stubSearch(repo, entity.FlightScheduleFareList{}, 0)

	res, err := u.SearchFlights(context.Background(), dto.FlightSearchRequest{
		Origin: "XXX", Destination: "YYY", DepartureDate: "2026-12-20",
	})
	require.NoError(t, err)
	assert.Empty(t, res.Flights)
	assert.Equal(t, int64(0), res.TotalItem)
	assert.Equal(t, int64(0), res.TotalPage)
}

func TestSearchFlights_RoundTrip(t *testing.T) {
	u, repo := newFlightSearchUsecase(t)
	calls := 0
	repo.SearchFunc = func(ctx context.Context, db *gorm.DB, out *entity.FlightScheduleFareList, count *int64, originCode, destinationCode string, date time.Time, cabinClass, sort string, passengers, page, size int) error {
		calls++
		rows := sampleRows()
		rows[0].OriginCode = originCode
		rows[0].DestinationCode = destinationCode
		*out = rows
		*count = 1
		return nil
	}

	res, err := u.SearchFlights(context.Background(), dto.FlightSearchRequest{
		Origin: "CGK", Destination: "DPS", DepartureDate: "2026-12-20", ReturnDate: "2026-12-22",
	})
	require.NoError(t, err)
	assert.Equal(t, 2, calls)
	assert.Equal(t, "2026-12-22", res.ReturnDate)
	require.Len(t, res.ReturnFlights, 1)
	assert.Equal(t, "DPS", res.ReturnFlights[0].OriginCode)
	assert.Equal(t, "CGK", res.ReturnFlights[0].DestinationCode)
	require.NotNil(t, res.ReturnTotalItem)
	require.NotNil(t, res.ReturnTotalPage)
	assert.Equal(t, int64(1), *res.ReturnTotalItem)
	assert.Equal(t, int64(1), *res.ReturnTotalPage)
}

func TestSearchFlights_DefaultsAndPagination(t *testing.T) {
	u, repo := newFlightSearchUsecase(t)
	var gotPage, gotSize int
	var gotCabin, gotSort string
	repo.SearchFunc = func(ctx context.Context, db *gorm.DB, out *entity.FlightScheduleFareList, count *int64, originCode, destinationCode string, date time.Time, cabinClass, sort string, passengers, page, size int) error {
		gotPage, gotSize, gotCabin, gotSort = page, size, cabinClass, sort
		*out = entity.FlightScheduleFareList{}
		*count = 45
		return nil
	}

	res, err := u.SearchFlights(context.Background(), dto.FlightSearchRequest{
		Origin: "CGK", Destination: "DPS", DepartureDate: "2026-12-20",
	})
	require.NoError(t, err)
	assert.Equal(t, 1, gotPage)
	assert.Equal(t, 20, gotSize)
	assert.Equal(t, "ECONOMY", gotCabin)
	assert.Equal(t, "departure", gotSort)
	assert.Equal(t, 1, res.Passengers)
	assert.Equal(t, int64(3), res.TotalPage)
}

func TestSearchFlights_InvalidInputs(t *testing.T) {
	u, repo := newFlightSearchUsecase(t)
	stubSearch(repo, sampleRows(), 1)

	cases := []dto.FlightSearchRequest{
		{Origin: "CGK", Destination: "CGK", DepartureDate: "2026-12-20"},
		{Origin: "CGK", Destination: "DPS", DepartureDate: "20-12-2026"},
		{Origin: "CGK", Destination: "DPS", DepartureDate: "2026-12-20", ReturnDate: "2026-12-19"},
		{Origin: "CGK", Destination: "DPS", DepartureDate: "2026-12-20", Sort: "bogus"},
		{Origin: "CGK", Destination: "DPS", DepartureDate: "2026-12-20", Passengers: 10},
		{Origin: "CG", Destination: "DPS", DepartureDate: "2026-12-20"},
	}
	for _, tc := range cases {
		_, err := u.SearchFlights(context.Background(), tc)
		require.Error(t, err, "%+v", tc)
		assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode, "%+v", tc)
	}
}

func TestSearchFlights_SortPassThrough(t *testing.T) {
	u, repo := newFlightSearchUsecase(t)
	var gotSort string
	repo.SearchFunc = func(ctx context.Context, db *gorm.DB, out *entity.FlightScheduleFareList, count *int64, originCode, destinationCode string, date time.Time, cabinClass, sort string, passengers, page, size int) error {
		gotSort = sort
		*out = entity.FlightScheduleFareList{}
		*count = 0
		return nil
	}

	for _, sort := range []string{"price", "duration", "departure"} {
		_, err := u.SearchFlights(context.Background(), dto.FlightSearchRequest{
			Origin: "CGK", Destination: "DPS", DepartureDate: "2026-12-20", Sort: sort,
		})
		require.NoError(t, err)
		assert.Equal(t, sort, gotSort)
	}
}

func TestSearchFlights_CaseInsensitiveInput(t *testing.T) {
	u, repo := newFlightSearchUsecase(t)
	var gotCabin, gotSort string
	repo.SearchFunc = func(ctx context.Context, db *gorm.DB, out *entity.FlightScheduleFareList, count *int64, originCode, destinationCode string, date time.Time, cabinClass, sort string, passengers, page, size int) error {
		assert.Equal(t, "CGK", originCode)
		assert.Equal(t, "DPS", destinationCode)
		gotCabin, gotSort = cabinClass, sort
		*out = entity.FlightScheduleFareList{}
		*count = 0
		return nil
	}

	_, err := u.SearchFlights(context.Background(), dto.FlightSearchRequest{
		Origin: "cgk", Destination: "dps", DepartureDate: "2026-12-20",
		CabinClass: "economy", Sort: "Price",
	})
	require.NoError(t, err)
	assert.Equal(t, "ECONOMY", gotCabin)
	assert.Equal(t, "price", gotSort)
}

func TestSearchFlights_PassengersReachRepository(t *testing.T) {
	u, repo := newFlightSearchUsecase(t)
	var gotPassengers int
	repo.SearchFunc = func(ctx context.Context, db *gorm.DB, out *entity.FlightScheduleFareList, count *int64, originCode, destinationCode string, date time.Time, cabinClass, sort string, passengers, page, size int) error {
		gotPassengers = passengers
		*out = entity.FlightScheduleFareList{}
		*count = 0
		return nil
	}

	_, err := u.SearchFlights(context.Background(), dto.FlightSearchRequest{
		Origin: "CGK", Destination: "DPS", DepartureDate: "2026-12-20", Passengers: 4,
	})
	require.NoError(t, err)
	assert.Equal(t, 4, gotPassengers)
}

func fareRow() entity.FlightScheduleFare {
	dep := time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)
	return entity.FlightScheduleFare{
		ID: 7, AirlineCode: "GA", FlightNumber: "GA401", OriginCode: "CGK", DestinationCode: "DPS",
		DepartureAt: dep, ArrivalAt: dep.Add(3 * time.Hour),
		CabinClass: "ECONOMY", FareBasisCode: "Y",
		BasePriceCents: 850000, TaxCents: 120000, FeeCents: 35000,
		BaggageAllowanceKg: 20, Refundable: true, SeatsLeft: 42,
	}
}

func TestGetFare_Totals(t *testing.T) {
	u, repo := newFlightFareUsecase(t)
	stubFindFare(repo, fareRow())

	res, err := u.GetFare(context.Background(), dto.FlightFareRequest{
		ScheduleID: 7, Date: "2026-12-20", Passengers: 2,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(7), res.ScheduleID)
	assert.Equal(t, "ECONOMY", res.CabinClass)
	assert.Equal(t, int64(1005000), res.TotalPerPassengerCents)
	assert.Equal(t, int64(2010000), res.TotalPriceCents)
	assert.Equal(t, res.BasePriceCents+res.TaxCents+res.FeeCents, res.TotalPerPassengerCents)
	assert.Equal(t, res.TotalPerPassengerCents*2, res.TotalPriceCents)
	assert.Equal(t, 20.0, res.BaggageAllowanceKg)
	assert.True(t, res.Refundable)
	assert.Equal(t, 42, res.SeatsLeft)
	assert.Equal(t, "2026-12-20", res.Date)
}

func TestGetFare_NotFound(t *testing.T) {
	u, repo := newFlightFareUsecase(t)
	repo.FindFareFunc = func(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID int64, date time.Time, hasDate bool, cabinClass string) error {
		err := errors.New("record not found")
		err = errkit.SetCode(err, http.StatusNotFound)
		return err
	}

	_, err := u.GetFare(context.Background(), dto.FlightFareRequest{ScheduleID: 999})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestGetFare_InfraErrorStays5xx(t *testing.T) {
	u, repo := newFlightFareUsecase(t)
	repo.FindFareFunc = func(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID int64, date time.Time, hasDate bool, cabinClass string) error {
		return errors.New("connection refused")
	}

	_, err := u.GetFare(context.Background(), dto.FlightFareRequest{ScheduleID: 7})
	require.Error(t, err)
	assert.Equal(t, http.StatusInternalServerError, errkit.GetHTTPError(err).HTTPCode)
}

func TestGetFare_InvalidInputs(t *testing.T) {
	u, repo := newFlightFareUsecase(t)
	stubFindFare(repo, fareRow())

	cases := []dto.FlightFareRequest{
		{ScheduleID: 0},
		{ScheduleID: 7, Passengers: 10},
		{ScheduleID: 7, Date: "bogus"},
		{ScheduleID: 7, Date: "2026-12-20", DepartureDate: "2026-12-21"},
		{ScheduleID: 7, CabinClass: "bogus"},
	}
	for _, tc := range cases {
		_, err := u.GetFare(context.Background(), tc)
		require.Error(t, err, "%+v", tc)
		assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode, "%+v", tc)
	}
}

func TestGetFare_DefaultsAndAlias(t *testing.T) {
	u, repo := newFlightFareUsecase(t)
	var gotHasDate bool
	var gotCabin string
	repo.FindFareFunc = func(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID int64, date time.Time, hasDate bool, cabinClass string) error {
		gotHasDate = hasDate
		gotCabin = cabinClass
		*fare = fareRow()
		return nil
	}

	res, err := u.GetFare(context.Background(), dto.FlightFareRequest{ScheduleID: 7, DepartureDate: "2026-12-20"})
	require.NoError(t, err)
	assert.Equal(t, 1, res.Passengers)
	assert.True(t, gotHasDate)
	assert.Equal(t, "ECONOMY", gotCabin)
	assert.Equal(t, "2026-12-20", res.Date)

	res, err = u.GetFare(context.Background(), dto.FlightFareRequest{ScheduleID: 7, CabinClass: "economy"})
	require.NoError(t, err)
	assert.False(t, gotHasDate)
	assert.Equal(t, "ECONOMY", gotCabin)
	assert.Equal(t, "2026-12-20", res.Date)
}
