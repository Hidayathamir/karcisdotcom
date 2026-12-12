package bookingusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func samplePaidBooking() entity.Booking {
	b := sampleBooking()
	dep := time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)
	paidAt := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	b.AirlineCode = "GA"
	b.FlightNumber = "GA401"
	b.OriginCode = "CGK"
	b.DestinationCode = "DPS"
	b.DepartureAt = dep
	b.ArrivalAt = dep.Add(3 * time.Hour)
	b.CabinClass = "ECONOMY"
	b.FareBasisCode = "Y"
	b.TotalPriceCents = 2010000
	b.Status = entity.BookingStatusPaid
	b.PaymentStatus = entity.BookingPaymentStatusPaid
	b.PaidAt = &paidAt
	return b
}

func TestGetETicket_PaidBookingIssuesTicket(t *testing.T) {
	u, bookingRepo, passengerRepo, _ := newBookingPassengerUsecase(t)

	bookingRepo.FindByCodeAndUserIDFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		require.Equal(t, "ABC123XYZ9", code)
		require.Equal(t, int64(5), userID)
		*booking = samplePaidBooking()
		return nil
	}
	passengerRepo.ListByBookingIDFunc = func(ctx context.Context, db *gorm.DB, rows *entity.BookingPassengerList, bookingID int64) error {
		require.Equal(t, int64(7), bookingID)
		*rows = entity.BookingPassengerList{
			{ID: 1, BookingID: 7, Type: entity.PassengerTypeAdult, Title: "MR", FirstName: "Eko", LastName: "Khannedy"},
			{ID: 2, BookingID: 7, Type: entity.PassengerTypeChild, Title: "MISS", FirstName: "Sari", LastName: "Khannedy"},
		}
		return nil
	}

	res, err := u.GetETicket(context.Background(), 5, "ABC123XYZ9")
	require.NoError(t, err)

	assert.Equal(t, "ABC123XYZ9", res.Code)
	assert.Equal(t, "PAID", res.Status)
	assert.Equal(t, "PAID", res.PaymentStatus)
	assert.Equal(t, "GA", res.AirlineCode)
	assert.Equal(t, "GA401", res.FlightNumber)
	assert.Equal(t, "CGK", res.OriginCode)
	assert.Equal(t, "DPS", res.DestinationCode)
	assert.Equal(t, "ECONOMY", res.CabinClass)
	assert.Equal(t, "Y", res.FareBasisCode)
	assert.Equal(t, 2, res.PassengerCount)
	assert.Equal(t, int64(2010000), res.TotalPriceCents)
	require.NotNil(t, res.PaidAt)
	// The reason The QR payload is exactly the booking reference, nothing more.
	assert.Equal(t, "ABC123XYZ9", res.QRPayload)
	require.Len(t, res.Passengers, 2)
	assert.Equal(t, "Eko", res.Passengers[0].FirstName)
	assert.Equal(t, "CHILD", res.Passengers[1].Type)
}

func TestGetETicket_UnpaidBookingIsConflict(t *testing.T) {
	for _, tc := range []struct {
		name   string
		modify func(*entity.Booking)
	}{
		{
			name: "pending unpaid",
			modify: func(b *entity.Booking) {
				b.Status = entity.BookingStatusPendingPayment
				b.PaymentStatus = entity.BookingPaymentStatusUnpaid
			},
		},
		{
			name: "failed payment",
			modify: func(b *entity.Booking) {
				b.Status = entity.BookingStatusPendingPayment
				b.PaymentStatus = entity.BookingPaymentStatusFailed
			},
		},
		{
			name: "paid status but payment not paid",
			modify: func(b *entity.Booking) {
				b.PaymentStatus = entity.BookingPaymentStatusUnpaid
			},
		},
		{
			name: "pending status but payment paid",
			modify: func(b *entity.Booking) {
				b.Status = entity.BookingStatusPendingPayment
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u, bookingRepo, passengerRepo, _ := newBookingPassengerUsecase(t)

			bookingRepo.FindByCodeAndUserIDFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
				row := samplePaidBooking()
				tc.modify(&row)
				*booking = row
				return nil
			}
			// The reason A rejected ticket must never reach the roster read.
			passengerRepo.ListByBookingIDFunc = func(ctx context.Context, db *gorm.DB, rows *entity.BookingPassengerList, bookingID int64) error {
				t.Fatal("must not list passengers for an unpaid ticket")
				return nil
			}

			res, err := u.GetETicket(context.Background(), 5, "ABC123XYZ9")
			require.Error(t, err)
			assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
			assert.Empty(t, res.Code)
			assert.Empty(t, res.QRPayload)
		})
	}
}

func TestGetETicket_OtherUserBookingIs404(t *testing.T) {
	u, bookingRepo, passengerRepo, _ := newBookingPassengerUsecase(t)

	bookingRepo.FindByCodeAndUserIDFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		return errkit.SetCode(errors.New("record not found"), http.StatusNotFound)
	}
	passengerRepo.ListByBookingIDFunc = func(ctx context.Context, db *gorm.DB, rows *entity.BookingPassengerList, bookingID int64) error {
		t.Fatal("must not list passengers for another user's booking")
		return nil
	}

	res, err := u.GetETicket(context.Background(), 6, "ABC123XYZ9")
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
	assert.Empty(t, res.QRPayload)
}

func TestGetETicket_InvalidInputs(t *testing.T) {
	u, _, _, _ := newBookingPassengerUsecase(t)

	for _, tc := range []struct {
		userID int64
		code   string
	}{
		{0, "ABC123XYZ9"},
		{5, ""},
		{5, "   "},
	} {
		_, err := u.GetETicket(context.Background(), tc.userID, tc.code)
		require.Error(t, err)
		assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
	}
}
