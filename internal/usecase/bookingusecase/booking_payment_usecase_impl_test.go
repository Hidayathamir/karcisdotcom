package bookingusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/internal/mock"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func samplePayableBooking() entity.Booking {
	b := sampleBooking()
	b.Status = entity.BookingStatusPendingPayment
	b.PaymentStatus = entity.BookingPaymentStatusUnpaid
	b.TotalPriceCents = 2010000
	return b
}

func TestMockPayment_SuccessMarksPaid(t *testing.T) {
	u, bookingRepo, passengerRepo, sqlMockDB := newBookingPaymentUsecase(t)
	u.FareClassRepository.(*mock.FareClassRepositoryMock).ReturnSeatsFunc = func(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) error {
		t.Fatal("successful payment keeps the seats; must not return them")
		return nil
	}
	u.FareClassRepository.(*mock.FareClassRepositoryMock).TryDecrementSeatsFunc = func(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) (bool, error) {
		t.Fatal("payment must not claim seats")
		return false, nil
	}

	bookingRepo.FindByCodeAndUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		require.Equal(t, "ABC123XYZ9", code)
		require.Equal(t, int64(5), userID)
		*booking = samplePayableBooking()
		return nil
	}
	passengerRepo.CountByBookingIDFunc = func(ctx context.Context, db *gorm.DB, count *int64, bookingID int64) error {
		require.Equal(t, int64(7), bookingID)
		*count = 2
		return nil
	}
	var updated *entity.Booking
	bookingRepo.UpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
		cp := *booking
		updated = &cp
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	before := time.Now().UTC()
	res, err := u.MockPayment(context.Background(), dto.MockPaymentRequest{UserID: 5, Code: "ABC123XYZ9"})
	after := time.Now().UTC()

	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Equal(t, entity.BookingStatusPaid, updated.Status)
	assert.Equal(t, entity.BookingPaymentStatusPaid, updated.PaymentStatus)
	assert.Equal(t, int64(2010000), updated.PaymentAmountCents)
	require.NotNil(t, updated.PaidAt)
	assert.False(t, updated.PaidAt.Before(before))
	assert.False(t, updated.PaidAt.After(after))

	assert.Equal(t, "ABC123XYZ9", res.Code)
	assert.Equal(t, "PAID", res.Status)
	assert.Equal(t, "PAID", res.PaymentStatus)
	assert.Equal(t, int64(2010000), res.AmountCents)
	assert.Equal(t, int64(2010000), res.PaymentAmountCents)
	assert.Equal(t, 2, res.PassengerCount)
	require.NotNil(t, res.PaidAt)
	assert.Equal(t, *updated.PaidAt, *res.PaidAt)
}

func TestMockPayment_FailedKeepsPendingForRetry(t *testing.T) {
	u, bookingRepo, passengerRepo, sqlMockDB := newBookingPaymentUsecase(t)
	// The reason FAILED must not return seats is because it keeps the hold for
	// retry, so seats stay claimed and return only at expiry (sweeper) or
	// cancel; returning here would oversell on a successful retry.
	u.FareClassRepository.(*mock.FareClassRepositoryMock).ReturnSeatsFunc = func(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) error {
		t.Fatal("failed payment keeps pending for retry; seats must stay claimed until expiry/cancel")
		return nil
	}

	bookingRepo.FindByCodeAndUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		*booking = samplePayableBooking()
		return nil
	}
	passengerRepo.CountByBookingIDFunc = func(ctx context.Context, db *gorm.DB, count *int64, bookingID int64) error {
		*count = 2
		return nil
	}
	var updated *entity.Booking
	bookingRepo.UpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
		cp := *booking
		updated = &cp
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	res, err := u.MockPayment(context.Background(), dto.MockPaymentRequest{UserID: 5, Code: "ABC123XYZ9", Result: "failed"})
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Equal(t, entity.BookingStatusPendingPayment, updated.Status)
	assert.Equal(t, entity.BookingPaymentStatusFailed, updated.PaymentStatus)
	assert.Equal(t, int64(0), updated.PaymentAmountCents)
	assert.Nil(t, updated.PaidAt)

	assert.Equal(t, "PENDING_PAYMENT", res.Status)
	assert.Equal(t, "FAILED", res.PaymentStatus)
	assert.Nil(t, res.PaidAt)
}

func TestMockPayment_AlreadyPaidIsIdempotent(t *testing.T) {
	u, bookingRepo, passengerRepo, sqlMockDB := newBookingPaymentUsecase(t)

	paidAt := time.Now().UTC().Add(-time.Minute)
	bookingRepo.FindByCodeAndUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		row := samplePayableBooking()
		row.Status = entity.BookingStatusPaid
		row.PaymentStatus = entity.BookingPaymentStatusPaid
		row.PaymentAmountCents = row.TotalPriceCents
		row.PaidAt = &paidAt
		row.HoldExpiresAt = time.Now().UTC().Add(-time.Hour)
		*booking = row
		return nil
	}
	passengerRepo.CountByBookingIDFunc = func(ctx context.Context, db *gorm.DB, count *int64, bookingID int64) error {
		t.Fatal("paid replay must not re-check the roster")
		return nil
	}
	bookingRepo.UpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
		t.Fatal("paid replay must not write")
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	res, err := u.MockPayment(context.Background(), dto.MockPaymentRequest{UserID: 5, Code: "ABC123XYZ9", Result: "FAILED"})
	require.NoError(t, err)
	assert.Equal(t, "PAID", res.Status)
	assert.Equal(t, "PAID", res.PaymentStatus)
	assert.Equal(t, int64(2010000), res.PaymentAmountCents)
	require.NotNil(t, res.PaidAt)
	assert.True(t, res.PaidAt.Equal(paidAt))
}

func TestMockPayment_PassengerMismatchIsConflict(t *testing.T) {
	u, bookingRepo, passengerRepo, sqlMockDB := newBookingPaymentUsecase(t)

	bookingRepo.FindByCodeAndUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		*booking = samplePayableBooking()
		return nil
	}
	passengerRepo.CountByBookingIDFunc = func(ctx context.Context, db *gorm.DB, count *int64, bookingID int64) error {
		*count = 1
		return nil
	}
	bookingRepo.UpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
		t.Fatal("must not pay on a roster mismatch")
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	_, err := u.MockPayment(context.Background(), dto.MockPaymentRequest{UserID: 5, Code: "ABC123XYZ9"})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}

func TestMockPayment_HoldExpiredIsConflict(t *testing.T) {
	u, bookingRepo, passengerRepo, sqlMockDB := newBookingPaymentUsecase(t)

	bookingRepo.FindByCodeAndUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		row := samplePayableBooking()
		row.HoldExpiresAt = time.Now().UTC().Add(-time.Minute)
		*booking = row
		return nil
	}
	passengerRepo.CountByBookingIDFunc = func(ctx context.Context, db *gorm.DB, count *int64, bookingID int64) error {
		t.Fatal("must not count passengers after the hold expired")
		return nil
	}
	bookingRepo.UpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
		t.Fatal("must not pay after the hold expired")
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	_, err := u.MockPayment(context.Background(), dto.MockPaymentRequest{UserID: 5, Code: "ABC123XYZ9"})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}

func TestMockPayment_OtherUserBookingIs404(t *testing.T) {
	u, bookingRepo, _, sqlMockDB := newBookingPaymentUsecase(t)

	bookingRepo.FindByCodeAndUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		return errkit.SetCode(errors.New("record not found"), http.StatusNotFound)
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	_, err := u.MockPayment(context.Background(), dto.MockPaymentRequest{UserID: 6, Code: "ABC123XYZ9"})
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestMockPayment_InvalidInputs(t *testing.T) {
	u, _, _, _ := newBookingPaymentUsecase(t)

	cases := []dto.MockPaymentRequest{
		{UserID: 0, Code: "ABC123XYZ9"},
		{UserID: 5, Code: ""},
		{UserID: 5, Code: "ABC123XYZ9", Result: "MAYBE"},
	}
	for _, tc := range cases {
		_, err := u.MockPayment(context.Background(), tc)
		require.Error(t, err, "%+v", tc)
		assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode, "%+v", tc)
	}
}

func TestMockPayment_ExpiredBookingIsConflict(t *testing.T) {
	u, bookingRepo, passengerRepo, sqlMockDB := newBookingPaymentUsecase(t)

	bookingRepo.FindByCodeAndUserIDForUpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		row := samplePayableBooking()
		row.Status = entity.BookingStatusExpired
		*booking = row
		return nil
	}
	passengerRepo.CountByBookingIDFunc = func(ctx context.Context, db *gorm.DB, count *int64, bookingID int64) error {
		t.Fatal("must not count passengers for an EXPIRED booking")
		return nil
	}
	bookingRepo.UpdateFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
		t.Fatal("must not update an EXPIRED booking")
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	_, err := u.MockPayment(context.Background(), dto.MockPaymentRequest{UserID: 5, Code: "ABC123XYZ9"})
	require.Error(t, err)
	assert.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}
