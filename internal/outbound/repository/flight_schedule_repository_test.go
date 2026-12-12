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

func sampleSchedule() entity.FlightSchedule {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	dep := time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)
	return entity.FlightSchedule{
		ID: 1, AirlineCode: "GA", FlightNumber: "GA401", OriginCode: "CGK", DestinationCode: "DPS",
		DepartureAt: dep, ArrivalAt: dep.Add(175 * time.Minute),
		CreatedAt: now, UpdatedAt: now,
	}
}

func scheduleColumns() []string {
	return []string{"id", "airline_code", "flight_number", "origin_code", "destination_code", "departure_at", "arrival_at", "created_at", "updated_at", "deleted_at"}
}

func TestFlightScheduleRepositoryImpl_CreateAndFindByID(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewFlightScheduleRepository(nil)

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectQuery(`INSERT INTO "flight_schedules"`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	sqlMockDB.ExpectCommit()

	schedule := sampleSchedule()
	err := repo.Create(context.Background(), gormDB, &schedule)
	require.NoError(t, err)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())

	sqlMockDB.ExpectQuery(`SELECT \* FROM "flight_schedules" WHERE id = `).
		WithArgs(int64(1), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(scheduleColumns()).
			AddRow(1, "GA", "GA401", "CGK", "DPS", sampleSchedule().DepartureAt, sampleSchedule().ArrivalAt, sampleSchedule().CreatedAt, sampleSchedule().UpdatedAt, nil))

	got := entity.FlightSchedule{}
	err = repo.FindByID(context.Background(), gormDB, &got, 1)
	require.NoError(t, err)
	assert.Equal(t, "GA401", got.FlightNumber)
	assert.Equal(t, "CGK", got.OriginCode)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}

func TestFlightScheduleRepositoryImpl_FindByIDNotFoundIs404(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewFlightScheduleRepository(nil)

	sqlMockDB.ExpectQuery(`SELECT \* FROM "flight_schedules" WHERE id = `).
		WithArgs(int64(999), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(scheduleColumns()))

	got := entity.FlightSchedule{}
	err := repo.FindByID(context.Background(), gormDB, &got, 999)
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestFlightScheduleRepositoryImpl_FindByRouteAndFindAll(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewFlightScheduleRepository(nil)

	sqlMockDB.ExpectQuery(`SELECT \* FROM "flight_schedules" WHERE origin_code = \$1 AND destination_code = \$2`).
		WithArgs("CGK", "DPS").
		WillReturnRows(sqlmock.NewRows(scheduleColumns()).
			AddRow(1, "GA", "GA401", "CGK", "DPS", sampleSchedule().DepartureAt, sampleSchedule().ArrivalAt, sampleSchedule().CreatedAt, sampleSchedule().UpdatedAt, nil))

	rows := entity.FlightScheduleList{}
	err := repo.FindByRoute(context.Background(), gormDB, &rows, "CGK", "DPS")
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "GA401", rows[0].FlightNumber)

	sqlMockDB.ExpectQuery(`SELECT \* FROM "flight_schedules"`).
		WillReturnRows(sqlmock.NewRows(scheduleColumns()).
			AddRow(1, "GA", "GA401", "CGK", "DPS", sampleSchedule().DepartureAt, sampleSchedule().ArrivalAt, sampleSchedule().CreatedAt, sampleSchedule().UpdatedAt, nil))

	rows = entity.FlightScheduleList{}
	err = repo.FindAll(context.Background(), gormDB, &rows)
	require.NoError(t, err)
	require.Len(t, rows, 1)
}

func TestFlightScheduleRepositoryImpl_FindByFlightNumberAndDeparture(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewFlightScheduleRepository(nil)

	sqlMockDB.ExpectQuery(`SELECT \* FROM "flight_schedules" WHERE flight_number = \$1 AND departure_at = \$2`).
		WithArgs("GA401", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(scheduleColumns()).
			AddRow(1, "GA", "GA401", "CGK", "DPS", sampleSchedule().DepartureAt, sampleSchedule().ArrivalAt, sampleSchedule().CreatedAt, sampleSchedule().UpdatedAt, nil))

	got := entity.FlightSchedule{}
	err := repo.FindByFlightNumberAndDeparture(context.Background(), gormDB, &got, "GA401", sampleSchedule().DepartureAt)
	require.NoError(t, err)
	assert.Equal(t, "GA401", got.FlightNumber)
}
