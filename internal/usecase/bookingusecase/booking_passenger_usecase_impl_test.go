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

func sampleBooking() entity.Booking {
	return entity.Booking{ID: 7, Code: "ABC123XYZ9", UserID: 5, PassengerCount: 2, HoldExpiresAt: time.Now().UTC().Add(time.Hour)}
}

func TestAddPassengers_SuccessAppendsRoster(t *testing.T) {
	u, bookingRepo, passengerRepo, sqlMockDB := newBookingPassengerUsecase(t)

	bookingRepo.FindByCodeAndUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		require.Equal(t, "ABC123XYZ9", code)
		require.Equal(t, int64(5), userID)
		*booking = sampleBooking()
		return nil
	}
	passengerRepo.CountByBookingIDFunc = func(ctx context.Context, db *gorm.DB, count *int64, bookingID int64) error {
		require.Equal(t, int64(7), bookingID)
		*count = 0
		return nil
	}
	var created *entity.BookingPassengerList
	passengerRepo.CreateBatchFunc = func(ctx context.Context, db *gorm.DB, passengers *entity.BookingPassengerList) error {
		rows := *passengers
		for i := range rows {
			rows[i].ID = int64(i + 1)
		}
		*passengers = rows
		cp := make(entity.BookingPassengerList, len(rows))
		copy(cp, rows)
		created = &cp
		return nil
	}

	passengerRepo.ListByBookingIDFunc = func(ctx context.Context, db *gorm.DB, rows *entity.BookingPassengerList, bookingID int64) error {
		*rows = entity.BookingPassengerList{
			{ID: 1, BookingID: 7, Type: entity.PassengerTypeAdult, Title: "MR", FirstName: "Eko", LastName: "Khannedy"},
			{ID: 2, BookingID: 7, Type: entity.PassengerTypeChild, Title: "MISS", FirstName: "Sari", LastName: "Khannedy"},
		}
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	res, err := u.AddPassengers(context.Background(), dto.AddBookingPassengersRequest{
		UserID: 5,
		Code:   "ABC123XYZ9",
		Passengers: []dto.BookingPassengerRequest{
			{Type: "adult", Title: "mr", FirstName: "  Eko ", LastName: "Khannedy", IDNumber: " 3271 "},
			{Type: "CHILD", Title: "MISS", FirstName: "Sari", LastName: "Khannedy"},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, created)
	assert.Equal(t, "ABC123XYZ9", res.Code)
	assert.Equal(t, 2, res.PassengerCount)
	require.Len(t, res.Passengers, 2)
	assert.Equal(t, entity.PassengerTypeAdult, (*created)[0].Type)
	assert.Equal(t, "MR", (*created)[0].Title)
	assert.Equal(t, "Eko", (*created)[0].FirstName)
	assert.Equal(t, "3271", (*created)[0].IDNumber)
	assert.Equal(t, entity.PassengerTypeChild, (*created)[1].Type)
	assert.Equal(t, int64(7), res.Passengers[0].BookingID)
	assert.Equal(t, "ADULT", res.Passengers[0].Type)
}

func TestAddPassengers_OverCapacityIsConflict(t *testing.T) {
	u, bookingRepo, passengerRepo, sqlMockDB := newBookingPassengerUsecase(t)

	bookingRepo.FindByCodeAndUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		*booking = sampleBooking()
		return nil
	}
	passengerRepo.CountByBookingIDFunc = func(ctx context.Context, db *gorm.DB, count *int64, bookingID int64) error {
		*count = 1
		return nil
	}
	passengerRepo.CreateBatchFunc = func(ctx context.Context, db *gorm.DB, passengers *entity.BookingPassengerList) error {
		t.Fatal("must not insert past the booked passenger count")
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	_, err := u.AddPassengers(context.Background(), dto.AddBookingPassengersRequest{
		UserID: 5,
		Code:   "ABC123XYZ9",
		Passengers: []dto.BookingPassengerRequest{
			{Type: "ADULT", Title: "MR", FirstName: "A", LastName: "B"},
			{Type: "ADULT", Title: "MR", FirstName: "C", LastName: "D"},
		},
	})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}

func TestAddPassengers_OtherUserBookingIs404(t *testing.T) {
	u, bookingRepo, _, sqlMockDB := newBookingPassengerUsecase(t)

	bookingRepo.FindByCodeAndUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		return errkit.SetCode(errors.New("record not found"), http.StatusNotFound)
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	_, err := u.AddPassengers(context.Background(), dto.AddBookingPassengersRequest{
		UserID: 6,
		Code:   "ABC123XYZ9",
		Passengers: []dto.BookingPassengerRequest{
			{Type: "ADULT", Title: "MR", FirstName: "A", LastName: "B"},
		},
	})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestAddPassengers_InvalidInputs(t *testing.T) {
	u, _, _, _ := newBookingPassengerUsecase(t)

	cases := []dto.AddBookingPassengersRequest{
		{UserID: 0, Code: "ABC123XYZ9", Passengers: []dto.BookingPassengerRequest{{Type: "ADULT", Title: "MR", FirstName: "A", LastName: "B"}}},
		{UserID: 5, Code: "", Passengers: []dto.BookingPassengerRequest{{Type: "ADULT", Title: "MR", FirstName: "A", LastName: "B"}}},
		{UserID: 5, Code: "ABC123XYZ9"},
		{UserID: 5, Code: "ABC123XYZ9", Passengers: []dto.BookingPassengerRequest{{Type: "SENIOR", Title: "MR", FirstName: "A", LastName: "B"}}},
		{UserID: 5, Code: "ABC123XYZ9", Passengers: []dto.BookingPassengerRequest{{Type: "ADULT", Title: "SIR", FirstName: "A", LastName: "B"}}},
		{UserID: 5, Code: "ABC123XYZ9", Passengers: []dto.BookingPassengerRequest{{Type: "ADULT", Title: "MR", FirstName: "", LastName: "B"}}},
		{UserID: 5, Code: "ABC123XYZ9", Passengers: []dto.BookingPassengerRequest{{Type: "ADULT", Title: "MR", FirstName: "A", LastName: "  "}}},
	}
	for _, tc := range cases {
		_, err := u.AddPassengers(context.Background(), tc)
		require.Error(t, err, "%+v", tc)
		assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode, "%+v", tc)
	}
}

func TestListPassengers_Success(t *testing.T) {
	u, bookingRepo, passengerRepo, _ := newBookingPassengerUsecase(t)

	bookingRepo.FindByCodeAndUserIDFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		*booking = sampleBooking()
		return nil
	}
	passengerRepo.ListByBookingIDFunc = func(ctx context.Context, db *gorm.DB, rows *entity.BookingPassengerList, bookingID int64) error {
		*rows = entity.BookingPassengerList{
			{ID: 1, BookingID: 7, Type: entity.PassengerTypeAdult, Title: "MR", FirstName: "Eko", LastName: "Khannedy"},
			{ID: 2, BookingID: 7, Type: entity.PassengerTypeInfant, Title: "MISS", FirstName: "Sari", LastName: "Khannedy"},
		}
		return nil
	}

	res, err := u.ListPassengers(context.Background(), 5, "ABC123XYZ9")
	require.NoError(t, err)
	assert.Equal(t, "ABC123XYZ9", res.Code)
	assert.Equal(t, 2, res.PassengerCount)
	require.Len(t, res.Passengers, 2)
	assert.Equal(t, "INFANT", res.Passengers[1].Type)
}

func TestListPassengers_OtherUserBookingIs404(t *testing.T) {
	u, bookingRepo, _, _ := newBookingPassengerUsecase(t)

	bookingRepo.FindByCodeAndUserIDFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		return errkit.SetCode(errors.New("record not found"), http.StatusNotFound)
	}

	_, err := u.ListPassengers(context.Background(), 6, "ABC123XYZ9")
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestListPassengers_InvalidInputs(t *testing.T) {
	u, _, _, _ := newBookingPassengerUsecase(t)

	for _, tc := range []struct {
		userID int64
		code   string
	}{
		{0, "ABC123XYZ9"},
		{5, ""},
		{5, "   "},
	} {
		_, err := u.ListPassengers(context.Background(), tc.userID, tc.code)
		require.Error(t, err)
		assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
	}
}

func TestAddPassengers_HoldExpiredIsConflict(t *testing.T) {
	u, bookingRepo, passengerRepo, sqlMockDB := newBookingPassengerUsecase(t)

	bookingRepo.FindByCodeAndUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		row := sampleBooking()
		row.HoldExpiresAt = time.Now().UTC().Add(-time.Minute)
		*booking = row
		return nil
	}
	passengerRepo.CreateBatchFunc = func(ctx context.Context, db *gorm.DB, passengers *entity.BookingPassengerList) error {
		t.Fatal("must not insert after the hold expired")
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	_, err := u.AddPassengers(context.Background(), dto.AddBookingPassengersRequest{
		UserID: 5,
		Code:   "ABC123XYZ9",
		Passengers: []dto.BookingPassengerRequest{
			{Type: "ADULT", Title: "MR", FirstName: "A", LastName: "B"},
		},
	})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}
