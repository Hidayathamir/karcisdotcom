package bookingusecase_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/internal/mock"
	"github.com/Hidayathamir/karcisdotcom/internal/usecase/bookingusecase"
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

func defaultFareClassRepo() *mock.FareClassRepositoryMock {
	repo := &mock.FareClassRepositoryMock{}
	repo.TryDecrementSeatsFunc = func(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) (bool, error) {
		return true, nil
	}
	repo.ReturnSeatsFunc = func(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) error {
		return nil
	}
	return repo
}

// newBookingUsecaseWithFareClass also returns the fare-class mock so seat
// tests can assert on decrement/return calls.
func newBookingUsecaseWithFareClass(t *testing.T) (*bookingusecase.BookingUsecaseImpl, *mock.BookingRepositoryMock, *mock.FlightFareRepositoryMock, *mock.FareClassRepositoryMock, sqlmock.Sqlmock) {
	t.Helper()

	u, bookingRepo, fareRepo, sqlMockDB := newBookingUsecase(t)
	fareClassRepo := defaultFareClassRepo()
	u.FareClassRepository = fareClassRepo
	return u, bookingRepo, fareRepo, fareClassRepo, sqlMockDB
}

func newBookingUsecase(t *testing.T) (*bookingusecase.BookingUsecaseImpl, *mock.BookingRepositoryMock, *mock.FlightFareRepositoryMock, sqlmock.Sqlmock) {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
	bookingRepo := &mock.BookingRepositoryMock{}
	fareRepo := &mock.FlightFareRepositoryMock{}

	u := &bookingusecase.BookingUsecaseImpl{
		DB:                   gormDB,
		BookingRepository:    bookingRepo,
		FlightFareRepository: fareRepo,
		FareClassRepository:  defaultFareClassRepo(),
	}

	return u, bookingRepo, fareRepo, sqlMockDB
}

func newBookingPaymentUsecase(t *testing.T) (*bookingusecase.BookingUsecaseImpl, *mock.BookingRepositoryMock, *mock.BookingPassengerRepositoryMock, sqlmock.Sqlmock) {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
	bookingRepo := &mock.BookingRepositoryMock{}
	passengerRepo := &mock.BookingPassengerRepositoryMock{}

	u := &bookingusecase.BookingUsecaseImpl{
		DB:                         gormDB,
		BookingRepository:          bookingRepo,
		BookingPassengerRepository: passengerRepo,
		FareClassRepository:        defaultFareClassRepo(),
	}

	return u, bookingRepo, passengerRepo, sqlMockDB
}

func newBookingPassengerUsecase(t *testing.T) (*bookingusecase.BookingUsecaseImpl, *mock.BookingRepositoryMock, *mock.BookingPassengerRepositoryMock, sqlmock.Sqlmock) {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
	bookingRepo := &mock.BookingRepositoryMock{}
	passengerRepo := &mock.BookingPassengerRepositoryMock{}

	u := &bookingusecase.BookingUsecaseImpl{
		DB:                         gormDB,
		BookingRepository:          bookingRepo,
		BookingPassengerRepository: passengerRepo,
		FareClassRepository:        defaultFareClassRepo(),
	}

	return u, bookingRepo, passengerRepo, sqlMockDB
}

func sampleFareRow() entity.FlightScheduleFare {
	dep := time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)
	return entity.FlightScheduleFare{
		ID: 1, FareClassID: 11, AirlineCode: "GA", FlightNumber: "GA401", OriginCode: "CGK", DestinationCode: "DPS",
		DepartureAt: dep, ArrivalAt: dep.Add(3 * time.Hour),
		CabinClass: "ECONOMY", FareBasisCode: "Y",
		BasePriceCents: 850000, TaxCents: 120000, FeeCents: 35000,
		BaggageAllowanceKg: 20, Refundable: true, SeatsLeft: 42,
	}
}
