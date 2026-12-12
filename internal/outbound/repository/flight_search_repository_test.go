package repository_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/repository"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func fareColumns() []string {
	return []string{"id", "fare_class_id", "airline_code", "flight_number", "origin_code", "destination_code", "departure_at", "arrival_at", "cabin_class", "fare_basis_code", "base_price_cents", "tax_cents", "fee_cents", "baggage_allowance_kg", "refundable", "seats_left"}
}

func TestFlightSearchRepositoryImpl_SearchCountAndPage(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewFlightSearchRepository(nil)
	date := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	dep := time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)

	sqlMockDB.ExpectQuery(`SELECT count\(\*\) FROM "flight_schedules" JOIN fare_classes`).
		WithArgs("CGK", "DPS", sqlmock.AnyArg(), sqlmock.AnyArg(), "ECONOMY", 2).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))
	sqlMockDB.ExpectQuery(`SELECT .* FROM "flight_schedules" JOIN fare_classes`).
		WithArgs("CGK", "DPS", sqlmock.AnyArg(), sqlmock.AnyArg(), "ECONOMY", 2, sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(fareColumns()).
			AddRow(1, 11, "GA", "GA401", "CGK", "DPS", dep, dep.Add(175*time.Minute), "ECONOMY", "Y", 850000, 120000, 35000, 20.0, true, 42))

	rows := entity.FlightScheduleFareList{}
	var count int64
	err := repo.Search(context.Background(), gormDB, &rows, &count, "CGK", "DPS", date, "ECONOMY", "price", 2, 1, 20)
	require.NoError(t, err)
	assert.Equal(t, int64(3), count)
	require.Len(t, rows, 1)
	assert.Equal(t, "GA401", rows[0].FlightNumber)
	assert.Equal(t, int64(11), rows[0].FareClassID)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}

func TestFlightSearchRepositoryImpl_InvalidSortIs400(t *testing.T) {
	gormDB, _ := newFakeDB(t)
	repo := repository.NewFlightSearchRepository(nil)
	date := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)

	rows := entity.FlightScheduleFareList{}
	var count int64
	err := repo.Search(context.Background(), gormDB, &rows, &count, "CGK", "DPS", date, "ECONOMY", "banana", 1, 1, 20)
	require.Error(t, err)
	assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
}

func TestFlightSearchRepositoryImpl_EmptySortDefaultsToDeparture(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewFlightSearchRepository(nil)
	date := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)

	sqlMockDB.ExpectQuery(`SELECT count\(\*\) FROM "flight_schedules"`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	sqlMockDB.ExpectQuery(`SELECT flight_schedules\.id`).
		WillReturnRows(sqlmock.NewRows(fareColumns()))

	rows := entity.FlightScheduleFareList{}
	var count int64
	err := repo.Search(context.Background(), gormDB, &rows, &count, "CGK", "DPS", date, "ECONOMY", "", 1, 1, 20)
	require.NoError(t, err)
	assert.Equal(t, int64(0), count)
	assert.Empty(t, rows)
}
