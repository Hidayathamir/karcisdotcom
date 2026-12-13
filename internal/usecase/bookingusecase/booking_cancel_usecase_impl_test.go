package bookingusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestCancelBooking_UnpaidBecomesCancelled(t *testing.T) {
	u, bookingRepo, _, fareClassRepo, sqlMockDB := newBookingUsecaseWithFareClass(t)
	_ = fareClassRepo

	bookingRepo.FindByCodeAndUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		require.Equal(t, "ABC123XYZ9", code)
		require.Equal(t, int64(5), userID)
		row := sampleOrderBooking()
		fareID := int64(11)
		row.FareClassID = &fareID
		*booking = row
		return nil
	}
	bookingRepo.UpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
		assert.Equal(t, entity.BookingStatusCancelled, booking.Status)
		assert.Equal(t, "plans changed", booking.CancelReason)
		assert.NotNil(t, booking.CancelledAt)
		assert.Equal(t, int64(0), booking.RefundAmountCents)
		assert.Nil(t, booking.RefundedAt)
		return nil
	}
	var returned int
	fareClassRepo.ReturnSeatsFunc = func(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) error {
		returned++
		assert.Equal(t, int64(11), fareClassID)
		assert.Equal(t, 2, seats, "unpaid cancel returns the booked passenger count")
		return nil
	}
	fareClassRepo.TryDecrementSeatsFunc = func(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) (bool, error) {
		t.Fatal("cancel must not claim seats")
		return false, nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	res, err := u.CancelBooking(context.Background(), dto.CancelBookingRequest{UserID: 5, Code: " ABC123XYZ9 ", Reason: " plans changed "})
	require.NoError(t, err)

	assert.Equal(t, "ABC123XYZ9", res.Code)
	assert.Equal(t, "CANCELLED", res.Status)
	assert.Equal(t, "UNPAID", res.PaymentStatus)
	assert.Equal(t, "plans changed", res.CancelReason)
	assert.NotEmpty(t, res.CancelledAt)
	assert.Equal(t, int64(0), res.RefundAmountCents)
	assert.Empty(t, res.RefundedAt)
	assert.Equal(t, 1, returned, "seats returned exactly once")
}

func TestCancelBooking_PaidBecomesRefunded(t *testing.T) {
	u, bookingRepo, _, fareClassRepo, sqlMockDB := newBookingUsecaseWithFareClass(t)

	bookingRepo.FindByCodeAndUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		row := sampleOrderBooking()
		fareID := int64(11)
		row.FareClassID = &fareID
		row.Status = entity.BookingStatusPaid
		row.PaymentStatus = entity.BookingPaymentStatusPaid
		row.PaymentAmountCents = row.TotalPriceCents
		paidAt := row.HoldExpiresAt
		row.PaidAt = &paidAt
		*booking = row
		return nil
	}
	bookingRepo.UpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
		assert.Equal(t, entity.BookingStatusRefunded, booking.Status)
		assert.Equal(t, entity.BookingPaymentStatusRefunded, booking.PaymentStatus)
		assert.Equal(t, int64(2010000), booking.RefundAmountCents)
		assert.NotNil(t, booking.RefundedAt)
		assert.NotNil(t, booking.PaidAt)
		return nil
	}
	var returned int
	fareClassRepo.ReturnSeatsFunc = func(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) error {
		returned++
		assert.Equal(t, int64(11), fareClassID)
		assert.Equal(t, 2, seats, "paid cancel (refund) returns the booked seats")
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	res, err := u.CancelBooking(context.Background(), dto.CancelBookingRequest{UserID: 5, Code: "ABC123XYZ9", Reason: "schedule change"})
	require.NoError(t, err)

	assert.Equal(t, "REFUNDED", res.Status)
	assert.Equal(t, "REFUNDED", res.PaymentStatus)
	assert.Equal(t, int64(2010000), res.RefundAmountCents)
	assert.NotEmpty(t, res.CancelledAt)
	assert.NotEmpty(t, res.RefundedAt)
	assert.Equal(t, 1, returned, "seats returned exactly once on refund")
}

func TestCancelBooking_SecondCancelIsConflict(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status entity.BookingStatus
	}{
		{"cancelled", entity.BookingStatusCancelled},
		{"refunded", entity.BookingStatusRefunded},
		{"refund pending", entity.BookingStatusRefundPending},
		{"expired", entity.BookingStatusExpired},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u, bookingRepo, _, fareClassRepo, sqlMockDB := newBookingUsecaseWithFareClass(t)

			bookingRepo.FindByCodeAndUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
				row := sampleOrderBooking()
				fareID := int64(11)
				row.FareClassID = &fareID
				row.Status = tc.status
				*booking = row
				return nil
			}
			bookingRepo.UpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
				t.Fatal("must not update an already-cancelled booking")
				return nil
			}
			fareClassRepo.ReturnSeatsFunc = func(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) error {
				t.Fatal("already-terminal booking must not return seats again (double return)")
				return nil
			}

			sqlMockDB.ExpectBegin()
			sqlMockDB.ExpectRollback()

			res, err := u.CancelBooking(context.Background(), dto.CancelBookingRequest{UserID: 5, Code: "ABC123XYZ9", Reason: "again"})
			require.Error(t, err)
			assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
			assert.Empty(t, res.Code)
		})
	}
}

func TestCancelBooking_OtherUserIs404(t *testing.T) {
	u, bookingRepo, _, sqlMockDB := newBookingPassengerUsecase(t)

	bookingRepo.FindByCodeAndUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		return errkit.SetCode(errors.New("record not found"), http.StatusNotFound)
	}
	bookingRepo.UpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
		t.Fatal("must not update another user's booking")
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	res, err := u.CancelBooking(context.Background(), dto.CancelBookingRequest{UserID: 6, Code: "ABC123XYZ9", Reason: "x"})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
	assert.Empty(t, res.Code)
}

func TestCancelBooking_InvalidInputs(t *testing.T) {
	u, bookingRepo, _, _ := newBookingPassengerUsecase(t)
	bookingRepo.FindByCodeAndUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		t.Fatal("must not query for an invalid request")
		return nil
	}

	for _, tc := range []struct {
		name string
		req  dto.CancelBookingRequest
	}{
		{"no user", dto.CancelBookingRequest{Code: "ABC123XYZ9", Reason: "x"}},
		{"no code", dto.CancelBookingRequest{UserID: 5, Reason: "x"}},
		{"no reason", dto.CancelBookingRequest{UserID: 5, Code: "ABC123XYZ9"}},
		{"blank reason", dto.CancelBookingRequest{UserID: 5, Code: "ABC123XYZ9", Reason: "   "}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, err := u.CancelBooking(context.Background(), tc.req)
			require.Error(t, err)
			assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
			assert.Empty(t, res.Code)
		})
	}
}

func TestMockPayment_CancelledBookingIsConflict(t *testing.T) {
	u, bookingRepo, passengerRepo, sqlMockDB := newBookingPassengerUsecase(t)

	bookingRepo.FindByCodeAndUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		row := sampleBooking()
		row.Code = "ABC123XYZ9"
		row.Status = entity.BookingStatusCancelled
		row.PaymentStatus = entity.BookingPaymentStatusUnpaid
		*booking = row
		return nil
	}
	passengerRepo.CountByBookingIDFunc = func(ctx context.Context, db *gorm.DB, count *int64, bookingID int64) error {
		t.Fatal("must not count passengers for a cancelled booking payment")
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	res, err := u.MockPayment(context.Background(), dto.MockPaymentRequest{UserID: 5, Code: "ABC123XYZ9", Result: "SUCCESS"})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
	assert.Empty(t, res.Code)
}

func TestMockPayment_RefundedBookingIsConflict(t *testing.T) {
	u, bookingRepo, passengerRepo, sqlMockDB := newBookingPassengerUsecase(t)

	bookingRepo.FindByCodeAndUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		row := sampleBooking()
		row.Status = entity.BookingStatusRefunded
		row.PaymentStatus = entity.BookingPaymentStatusRefunded
		*booking = row
		return nil
	}
	passengerRepo.CountByBookingIDFunc = func(ctx context.Context, db *gorm.DB, count *int64, bookingID int64) error {
		t.Fatal("must not count passengers for a refunded booking payment")
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	_, err := u.MockPayment(context.Background(), dto.MockPaymentRequest{UserID: 5, Code: "ABC123XYZ9", Result: "SUCCESS"})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}

func TestMockPayment_PaidPaymentDriftedStatusIsConflict(t *testing.T) {
	u, bookingRepo, passengerRepo, sqlMockDB := newBookingPassengerUsecase(t)

	bookingRepo.FindByCodeAndUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		row := sampleBooking()
		row.Status = entity.BookingStatusRefunded
		row.PaymentStatus = entity.BookingPaymentStatusPaid
		*booking = row
		return nil
	}
	passengerRepo.CountByBookingIDFunc = func(ctx context.Context, db *gorm.DB, count *int64, bookingID int64) error {
		t.Fatal("must not count passengers for a drifted booking payment")
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	_, err := u.MockPayment(context.Background(), dto.MockPaymentRequest{UserID: 5, Code: "ABC123XYZ9", Result: "SUCCESS"})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}

func TestCancelBooking_NilFareSkipsReturn(t *testing.T) {
	u, bookingRepo, _, fareClassRepo, sqlMockDB := newBookingUsecaseWithFareClass(t)

	bookingRepo.FindByCodeAndUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		row := sampleOrderBooking()
		// The reason the fare pin is nil is because a legacy booking has
		// no seats to return on cancel.
		row.FareClassID = nil
		*booking = row
		return nil
	}
	bookingRepo.UpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
		return nil
	}
	fareClassRepo.ReturnSeatsFunc = func(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) error {
		t.Fatal("nil fare has no seats to return")
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	_, err := u.CancelBooking(context.Background(), dto.CancelBookingRequest{UserID: 5, Code: "ABC123XYZ9", Reason: "legacy"})
	require.NoError(t, err)
}
