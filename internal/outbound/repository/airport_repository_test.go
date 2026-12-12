package repository_test

import (
	"context"
	"errors"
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

func sampleAirport() entity.Airport {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	return entity.Airport{ID: 1, Code: "CGK", Name: "Soekarno-Hatta International Airport", City: "Jakarta", Country: "Indonesia", CreatedAt: now, UpdatedAt: now}
}

func airportColumns() []string {
	return []string{"id", "code", "name", "city", "country", "created_at", "updated_at", "deleted_at"}
}

func TestAirportRepositoryImpl_CreateAndFindByCode(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewAirportRepository(nil)

	// The reason GORM issues INSERT ... RETURNING as a query on Postgres.
	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectQuery(`INSERT INTO "airports"`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	sqlMockDB.ExpectCommit()

	airport := sampleAirport()
	err := repo.Create(context.Background(), gormDB, &airport)
	require.NoError(t, err)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())

	sqlMockDB.ExpectQuery(`SELECT \* FROM "airports" WHERE code = `).
		WithArgs("CGK", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(airportColumns()).
			AddRow(1, "CGK", "Soekarno-Hatta International Airport", "Jakarta", "Indonesia", sampleAirport().CreatedAt, sampleAirport().UpdatedAt, nil))

	got := entity.Airport{}
	err = repo.FindByCode(context.Background(), gormDB, &got, "CGK")
	require.NoError(t, err)
	assert.Equal(t, "CGK", got.Code)
	assert.Equal(t, "Jakarta", got.City)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}

func TestAirportRepositoryImpl_FindByCodeNotFoundIs404(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewAirportRepository(nil)

	sqlMockDB.ExpectQuery(`SELECT \* FROM "airports" WHERE code = `).
		WithArgs("XXX", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(airportColumns()))

	got := entity.Airport{}
	err := repo.FindByCode(context.Background(), gormDB, &got, "XXX")
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestAirportRepositoryImpl_CreateErrorPropagates(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewAirportRepository(nil)

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectQuery(`INSERT INTO "airports"`).
		WillReturnError(errors.New("boom"))
	sqlMockDB.ExpectRollback()

	airport := sampleAirport()
	err := repo.Create(context.Background(), gormDB, &airport)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "boom")
}

func TestAirportRepositoryImpl_FindByIDAndFindAll(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewAirportRepository(nil)

	sqlMockDB.ExpectQuery(`SELECT \* FROM "airports" WHERE id = `).
		WithArgs(int64(1), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(airportColumns()).
			AddRow(1, "CGK", "Soekarno-Hatta International Airport", "Jakarta", "Indonesia", sampleAirport().CreatedAt, sampleAirport().UpdatedAt, nil))

	got := entity.Airport{}
	err := repo.FindByID(context.Background(), gormDB, &got, 1)
	require.NoError(t, err)
	assert.Equal(t, "CGK", got.Code)

	sqlMockDB.ExpectQuery(`SELECT \* FROM "airports"`).
		WillReturnRows(sqlmock.NewRows(airportColumns()).
			AddRow(1, "CGK", "Soekarno-Hatta International Airport", "Jakarta", "Indonesia", sampleAirport().CreatedAt, sampleAirport().UpdatedAt, nil))

	rows := entity.AirportList{}
	err = repo.FindAll(context.Background(), gormDB, &rows)
	require.NoError(t, err)
	require.Len(t, rows, 1)
}
