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

func sampleAirline() entity.Airline {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	return entity.Airline{ID: 1, Code: "GA", Name: "Garuda Indonesia", CreatedAt: now, UpdatedAt: now}
}

func airlineColumns() []string {
	return []string{"id", "code", "name", "created_at", "updated_at", "deleted_at"}
}

func TestAirlineRepositoryImpl_CreateAndFindByCode(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewAirlineRepository(nil)

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectQuery(`INSERT INTO "airlines"`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	sqlMockDB.ExpectCommit()

	airline := sampleAirline()
	err := repo.Create(context.Background(), gormDB, &airline)
	require.NoError(t, err)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())

	sqlMockDB.ExpectQuery(`SELECT \* FROM "airlines" WHERE code = `).
		WithArgs("GA", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(airlineColumns()).
			AddRow(1, "GA", "Garuda Indonesia", sampleAirline().CreatedAt, sampleAirline().UpdatedAt, nil))

	got := entity.Airline{}
	err = repo.FindByCode(context.Background(), gormDB, &got, "GA")
	require.NoError(t, err)
	assert.Equal(t, "GA", got.Code)
	assert.Equal(t, "Garuda Indonesia", got.Name)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}

func TestAirlineRepositoryImpl_FindByIDNotFoundIs404(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewAirlineRepository(nil)

	sqlMockDB.ExpectQuery(`SELECT \* FROM "airlines" WHERE id = `).
		WithArgs(int64(999), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(airlineColumns()))

	got := entity.Airline{}
	err := repo.FindByID(context.Background(), gormDB, &got, 999)
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestAirlineRepositoryImpl_FindAll(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewAirlineRepository(nil)

	sqlMockDB.ExpectQuery(`SELECT \* FROM "airlines"`).
		WillReturnRows(sqlmock.NewRows(airlineColumns()).
			AddRow(1, "GA", "Garuda Indonesia", sampleAirline().CreatedAt, sampleAirline().UpdatedAt, nil))

	rows := entity.AirlineList{}
	err := repo.FindAll(context.Background(), gormDB, &rows)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "GA", rows[0].Code)
}
