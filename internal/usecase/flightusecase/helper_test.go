package flightusecase_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/internal/mock"
	"github.com/Hidayathamir/karcisdotcom/internal/usecase/flightusecase"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func newFakeDB(t *testing.T) (gormDB *gorm.DB, sqlMockDB sqlmock.Sqlmock) {
	t.Helper()

	var sqlDB *sql.DB
	var err error

	sqlDB, sqlMockDB, err = sqlmock.New()
	require.NoError(t, err)

	gormDB, err = gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, PreferSimpleProtocol: true}), &gorm.Config{})
	require.NoError(t, err)

	return gormDB, sqlMockDB
}

func newFlightSearchUsecase(t *testing.T) (*flightusecase.FlightUsecaseImpl, *mock.FlightSearchRepositoryMock) {
	t.Helper()

	gormDB, _ := newFakeDB(t)
	repo := &mock.FlightSearchRepositoryMock{}

	u := &flightusecase.FlightUsecaseImpl{
		DB:                     gormDB,
		FlightSearchRepository: repo,
	}

	return u, repo
}

func newFlightFareUsecase(t *testing.T) (*flightusecase.FlightUsecaseImpl, *mock.FlightFareRepositoryMock) {
	t.Helper()

	gormDB, _ := newFakeDB(t)
	repo := &mock.FlightFareRepositoryMock{}

	u := &flightusecase.FlightUsecaseImpl{
		DB:                   gormDB,
		FlightFareRepository: repo,
	}

	return u, repo
}

func stubFindFare(repo *mock.FlightFareRepositoryMock, row entity.FlightScheduleFare) {
	repo.FindFareFunc = func(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID int64, date time.Time, hasDate bool, cabinClass string) error {
		*fare = row
		return nil
	}
}

// The reason stubSearch fills rows/count the way the real repository would for one leg.
func stubSearch(repo *mock.FlightSearchRepositoryMock, rows entity.FlightScheduleFareList, total int64) {
	repo.SearchFunc = func(ctx context.Context, db *gorm.DB, out *entity.FlightScheduleFareList, count *int64, originCode, destinationCode string, date time.Time, cabinClass, sort string, passengers, page, size int) error {
		*out = rows
		*count = total
		return nil
	}
}
