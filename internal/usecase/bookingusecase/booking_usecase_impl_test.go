package bookingusecase_test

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

func TestCreate_SuccessSnapshotsFare(t *testing.T) {
	u, bookingRepo, fareRepo, fareClassRepo, sqlMockDB := newBookingUsecaseWithFareClass(t)

	var gotCabin string
	var gotHasDate bool
	fareRepo.FindFareFunc = func(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID int64, date time.Time, hasDate bool, cabinClass string) error {
		gotCabin = cabinClass
		gotHasDate = hasDate
		require.Equal(t, int64(1), scheduleID)
		*fare = sampleFareRow()
		return nil
	}

	var order []string
	fareClassRepo.TryDecrementSeatsFunc = func(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) (bool, error) {
		order = append(order, "decrement")
		require.Equal(t, int64(11), fareClassID)
		require.Equal(t, 2, seats)
		return true, nil
	}
	fareClassRepo.ReturnSeatsFunc = func(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) error {
		t.Fatal("must not return seats on a successful create")
		return nil
	}

	var created *entity.Booking
	bookingRepo.CreateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
		order = append(order, "create")
		booking.ID = 99
		copy := *booking
		created = &copy
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	before := time.Now().UTC()
	res, err := u.Create(context.Background(), dto.CreateBookingRequest{
		UserID: 5, ScheduleID: 1, PassengerCount: 2,
	})
	after := time.Now().UTC()

	require.NoError(t, err)
	require.NotNil(t, created)
	assert.Equal(t, "ECONOMY", gotCabin)
	assert.False(t, gotHasDate)

	assert.NotEmpty(t, res.Code)
	assert.Len(t, res.Code, 10)
	assert.Equal(t, int64(5), res.UserID)
	assert.Equal(t, int64(1), res.ScheduleID)
	require.NotNil(t, res.FareClassID)
	assert.Equal(t, int64(11), *res.FareClassID)
	assert.Equal(t, "GA401", res.FlightNumber)
	assert.Equal(t, "CGK", res.OriginCode)
	assert.Equal(t, "DPS", res.DestinationCode)
	assert.Equal(t, "ECONOMY", res.CabinClass)
	assert.Equal(t, "Y", res.FareBasisCode)
	assert.Equal(t, int64(850000), res.BasePriceCents)
	assert.Equal(t, int64(120000), res.TaxCents)
	assert.Equal(t, int64(35000), res.FeeCents)
	assert.Equal(t, int64(1005000), res.TotalPerPassengerCents)
	assert.Equal(t, int64(2010000), res.TotalPriceCents)
	assert.Equal(t, 2, res.PassengerCount)
	assert.Equal(t, "PENDING_PAYMENT", res.Status)
	assert.False(t, res.HoldExpiresAt.Before(before.Add(14*time.Minute)))
	assert.False(t, res.HoldExpiresAt.After(after.Add(16*time.Minute)))
	assert.Equal(t, created.Code, res.Code)
	assert.Equal(t, []string{"decrement", "create"}, order, "seats are claimed before the booking insert in the same transaction")
}

func TestCreate_DefaultsUseCheapestEconomyOnePassenger(t *testing.T) {
	u, bookingRepo, fareRepo, sqlMockDB := newBookingUsecase(t)

	var gotCabin string
	fareRepo.FindFareFunc = func(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID int64, date time.Time, hasDate bool, cabinClass string) error {
		gotCabin = cabinClass
		*fare = sampleFareRow()
		return nil
	}
	bookingRepo.CreateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	res, err := u.Create(context.Background(), dto.CreateBookingRequest{UserID: 5, ScheduleID: 1})
	require.NoError(t, err)
	assert.Equal(t, "ECONOMY", gotCabin)
	assert.Equal(t, 1, res.PassengerCount)
	assert.Equal(t, res.TotalPerPassengerCents, res.TotalPriceCents)
}

func TestCreate_ByFareClassID(t *testing.T) {
	u, bookingRepo, fareRepo, sqlMockDB := newBookingUsecase(t)

	fareRepo.FindFareByIDFunc = func(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID, fareClassID int64) error {
		require.Equal(t, int64(1), scheduleID)
		require.Equal(t, int64(11), fareClassID)
		*fare = sampleFareRow()
		return nil
	}
	bookingRepo.CreateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	res, err := u.Create(context.Background(), dto.CreateBookingRequest{
		UserID: 5, ScheduleID: 1, FareClassID: 11, CabinClass: "BUSINESS", PassengerCount: 1,
	})
	require.NoError(t, err)
	require.NotNil(t, res.FareClassID)
	assert.Equal(t, int64(11), *res.FareClassID)
	assert.Equal(t, "ECONOMY", res.CabinClass)
}

func TestCreate_ScheduleOrFareNotFound(t *testing.T) {
	u, bookingRepo, fareRepo, sqlMockDB := newBookingUsecase(t)

	fareRepo.FindFareFunc = func(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID int64, date time.Time, hasDate bool, cabinClass string) error {
		err := errors.New("record not found")
		return errkit.SetCode(err, http.StatusNotFound)
	}
	bookingRepo.CreateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
		t.Fatal("booking must not be created when the fare is missing")
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	_, err := u.Create(context.Background(), dto.CreateBookingRequest{UserID: 5, ScheduleID: 999})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestCreate_NotEnoughSeats(t *testing.T) {
	u, bookingRepo, fareRepo, fareClassRepo, sqlMockDB := newBookingUsecaseWithFareClass(t)

	// The reason only the atomic claim decides is because the snapshot still
	// shows plenty of seats; this is the oversell regression, where a
	// concurrent booking took the last seats after the snapshot was read.
	fareRepo.FindFareFunc = func(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID int64, date time.Time, hasDate bool, cabinClass string) error {
		*fare = sampleFareRow()
		return nil
	}
	fareClassRepo.TryDecrementSeatsFunc = func(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) (bool, error) {
		require.Equal(t, int64(11), fareClassID)
		require.Equal(t, 2, seats)
		return false, nil
	}
	bookingRepo.CreateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
		t.Fatal("booking must not be created when the atomic seat claim loses")
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	_, err := u.Create(context.Background(), dto.CreateBookingRequest{UserID: 5, ScheduleID: 1, PassengerCount: 2})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}

func TestCreate_InfraErrorStays5xx(t *testing.T) {
	u, _, fareRepo, sqlMockDB := newBookingUsecase(t)

	fareRepo.FindFareFunc = func(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID int64, date time.Time, hasDate bool, cabinClass string) error {
		return errors.New("connection refused")
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	_, err := u.Create(context.Background(), dto.CreateBookingRequest{UserID: 5, ScheduleID: 1})
	require.Error(t, err)
	assert.Equal(t, http.StatusInternalServerError, errkit.GetHTTPError(err).HTTPCode)
}

func TestCreate_InvalidInputs(t *testing.T) {
	u, _, _, _ := newBookingUsecase(t)

	cases := []dto.CreateBookingRequest{
		{UserID: 0, ScheduleID: 1},
		{UserID: 5, ScheduleID: 0},
		{UserID: 5, ScheduleID: 1, PassengerCount: 10},
		{UserID: 5, ScheduleID: 1, PassengerCount: -1},
		{UserID: 5, ScheduleID: 1, CabinClass: "bogus"},
	}
	for _, tc := range cases {
		_, err := u.Create(context.Background(), tc)
		require.Error(t, err, "%+v", tc)
		assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode, "%+v", tc)
	}
}

func TestCreate_CodesAreUnique(t *testing.T) {
	u, bookingRepo, fareRepo, sqlMockDB := newBookingUsecase(t)

	fareRepo.FindFareFunc = func(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID int64, date time.Time, hasDate bool, cabinClass string) error {
		*fare = sampleFareRow()
		return nil
	}
	bookingRepo.CreateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()
	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	one, err := u.Create(context.Background(), dto.CreateBookingRequest{UserID: 5, ScheduleID: 1})
	require.NoError(t, err)
	two, err := u.Create(context.Background(), dto.CreateBookingRequest{UserID: 5, ScheduleID: 1})
	require.NoError(t, err)
	assert.NotEqual(t, one.Code, two.Code)
}

func TestCreate_InsertFailureRollsBackClaim(t *testing.T) {
	u, bookingRepo, fareRepo, fareClassRepo, sqlMockDB := newBookingUsecaseWithFareClass(t)

	fareRepo.FindFareFunc = func(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID int64, date time.Time, hasDate bool, cabinClass string) error {
		*fare = sampleFareRow()
		return nil
	}
	claimed := false
	fareClassRepo.TryDecrementSeatsFunc = func(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) (bool, error) {
		claimed = true
		return true, nil
	}
	bookingRepo.CreateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
		return errors.New("duplicate code")
	}
	fareClassRepo.ReturnSeatsFunc = func(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) error {
		t.Fatal("rollback restores the claim; no compensating return may run inside the tx")
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	_, err := u.Create(context.Background(), dto.CreateBookingRequest{UserID: 5, ScheduleID: 1, PassengerCount: 1})
	require.Error(t, err)
	assert.True(t, claimed, "claim ran before the failing insert; rollback undoes it")
}
