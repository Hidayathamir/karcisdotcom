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

func TestFlightFareRepositoryImpl_FindFareCheapest(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewFlightFareRepository(nil)
	dep := time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)

	sqlMockDB.ExpectQuery(`SELECT .* FROM "flight_schedules" JOIN fare_classes`).
		WithArgs(int64(1), "ECONOMY", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(fareColumns()).
			AddRow(1, 11, "GA", "GA401", "CGK", "DPS", dep, dep.Add(175*time.Minute), "ECONOMY", "Y", 850000, 120000, 35000, 20.0, true, 42))

	fare := entity.FlightScheduleFare{}
	err := repo.FindFare(context.Background(), gormDB, &fare, 1, time.Time{}, false, "ECONOMY")
	require.NoError(t, err)
	assert.Equal(t, "GA401", fare.FlightNumber)
	assert.Equal(t, int64(850000), fare.BasePriceCents)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}

func TestFlightFareRepositoryImpl_FindFareNotFoundIs404(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewFlightFareRepository(nil)

	sqlMockDB.ExpectQuery(`SELECT .* FROM "flight_schedules" JOIN fare_classes`).
		WillReturnRows(sqlmock.NewRows(fareColumns()))

	fare := entity.FlightScheduleFare{}
	err := repo.FindFare(context.Background(), gormDB, &fare, 999, time.Time{}, false, "ECONOMY")
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestFlightFareRepositoryImpl_FindFareByIDExactRow(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewFlightFareRepository(nil)
	dep := time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)

	sqlMockDB.ExpectQuery(`SELECT .* FROM "flight_schedules" JOIN fare_classes`).
		WithArgs(int64(1), int64(11), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(fareColumns()).
			AddRow(1, 11, "GA", "GA401", "CGK", "DPS", dep, dep.Add(175*time.Minute), "BUSINESS", "J", 2450000, 320000, 75000, 30.0, true, 8))

	fare := entity.FlightScheduleFare{}
	err := repo.FindFareByID(context.Background(), gormDB, &fare, 1, 11)
	require.NoError(t, err)
	assert.Equal(t, int64(11), fare.FareClassID)
	assert.Equal(t, "BUSINESS", fare.CabinClass)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}

func TestFlightFareRepositoryImpl_FindFareByIDWrongScheduleIs404(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewFlightFareRepository(nil)

	sqlMockDB.ExpectQuery(`SELECT .* FROM "flight_schedules" JOIN fare_classes`).
		WithArgs(int64(2), int64(11), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(fareColumns()))

	fare := entity.FlightScheduleFare{}
	err := repo.FindFareByID(context.Background(), gormDB, &fare, 2, 11)
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}
