package e2etest

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type paymentBody struct {
	Data  dto.MockPaymentResponse `json:"data"`
	Error string                  `json:"error_message"`
}

func postMockPayment(t *testing.T, token, code string, req dto.MockPaymentRequest) (int, paymentBody) {
	t.Helper()

	bodyJSON, err := json.Marshal(req)
	require.NoError(t, err)

	httpReq, err := http.NewRequest(http.MethodPost, "http://127.0.0.1:3000/api/bookings/"+code+"/payment/mock", strings.NewReader(string(bodyJSON)))
	require.NoError(t, err)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	if token != "" {
		httpReq.Header.Set("Authorization", bearerToken(token))
	}

	res, err := http.DefaultClient.Do(httpReq)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	bytes, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	body := paymentBody{}
	require.NoError(t, json.Unmarshal(bytes, &body), "body: %s", string(bytes))
	return res.StatusCode, body
}

// createPaidReadyBooking creates a booking with an exact passenger roster: the
// precondition for a payable booking (F6 gate).
func createPaidReadyBooking(t *testing.T, token string, passengers int) dto.CreateBookingResponse {
	t.Helper()

	booking := createBookingForPassengers(t, token, passengers)
	roster := []dto.BookingPassengerRequest{
		{Type: "ADULT", Title: "MR", FirstName: "Eko", LastName: "Khannedy", IDNumber: "3271010101800001"},
	}
	if passengers == 2 {
		roster = samplePassengers()
	}
	status, body := postPassengers(t, token, booking.Code, dto.AddBookingPassengersRequest{Passengers: roster})
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	return booking
}

func bookingPaymentRow(t *testing.T, bookingID int64) entity.Booking {
	t.Helper()

	var row entity.Booking
	require.NoError(t, db.First(&row, bookingID).Error)
	return row
}

// bookingIDByCode resolves the numeric id for direct row checks.
func bookingIDByCode(t *testing.T, code string) int64 {
	t.Helper()

	var row entity.Booking
	require.NoError(t, db.Where("code = ?", code).First(&row).Error)
	return row.ID
}

// TestMockPaymentSuccessPaysBooking verifies F7 happy path: default success
// settles PAID with the snapshot total, on both the response and stored row.
func TestMockPaymentSuccessPaysBooking(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createPaidReadyBooking(t, token, 1)

	before := time.Now().UTC()
	status, body := postMockPayment(t, token, booking.Code, dto.MockPaymentRequest{})
	after := time.Now().UTC()
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)

	assert.Equal(t, booking.Code, body.Data.Code)
	assert.Equal(t, "PAID", body.Data.Status)
	assert.Equal(t, "PAID", body.Data.PaymentStatus)
	assert.Equal(t, booking.TotalPriceCents, body.Data.AmountCents)
	assert.Equal(t, booking.TotalPriceCents, body.Data.PaymentAmountCents)
	assert.Equal(t, 1, body.Data.PassengerCount)
	require.NotNil(t, body.Data.PaidAt)
	assert.False(t, body.Data.PaidAt.Before(before))
	assert.False(t, body.Data.PaidAt.After(after))

	row := bookingPaymentRow(t, bookingIDByCode(t, booking.Code))
	assert.Equal(t, entity.BookingStatusPaid, row.Status)
	assert.Equal(t, entity.BookingPaymentStatusPaid, row.PaymentStatus)
	assert.Equal(t, booking.TotalPriceCents, row.PaymentAmountCents)
	require.NotNil(t, row.PaidAt)
	// Postgres stores timestamptz at microsecond precision; the response
	// carries the in-memory timestamp, so compare within that truncation.
	assert.WithinDuration(t, *body.Data.PaidAt, *row.PaidAt, time.Second)
}

// TestMockPaymentFailedThenRetrySucceeds verifies a simulated failure records
// FAILED, keeps the booking PENDING_PAYMENT, and a retry inside the hold pays.
func TestMockPaymentFailedThenRetrySucceeds(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createPaidReadyBooking(t, token, 2)

	status, body := postMockPayment(t, token, booking.Code, dto.MockPaymentRequest{Result: "FAILED"})
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	assert.Equal(t, "PENDING_PAYMENT", body.Data.Status)
	assert.Equal(t, "FAILED", body.Data.PaymentStatus)
	assert.Equal(t, booking.TotalPriceCents, body.Data.AmountCents)
	assert.Equal(t, int64(0), body.Data.PaymentAmountCents)
	assert.Nil(t, body.Data.PaidAt)

	row := bookingPaymentRow(t, bookingIDByCode(t, booking.Code))
	assert.Equal(t, entity.BookingStatusPendingPayment, row.Status)
	assert.Equal(t, entity.BookingPaymentStatusFailed, row.PaymentStatus)
	assert.Equal(t, int64(0), row.PaymentAmountCents)
	assert.Nil(t, row.PaidAt)

	status, body = postMockPayment(t, token, booking.Code, dto.MockPaymentRequest{Result: "SUCCESS"})
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	assert.Equal(t, "PAID", body.Data.Status)
	assert.Equal(t, "PAID", body.Data.PaymentStatus)
	assert.Equal(t, booking.TotalPriceCents, body.Data.PaymentAmountCents)
	require.NotNil(t, body.Data.PaidAt)

	row = bookingPaymentRow(t, bookingIDByCode(t, booking.Code))
	assert.Equal(t, entity.BookingPaymentStatusPaid, row.PaymentStatus)
	assert.Equal(t, booking.TotalPriceCents, row.PaymentAmountCents)
	require.NotNil(t, row.PaidAt)
}

// TestMockPaymentRepeatIsIdempotent verifies repeat calls on a PAID booking
// return the stored outcome unchanged: even a "failed" repeat cannot un-pay,
// and a success repeat does not move paid_at.
func TestMockPaymentRepeatIsIdempotent(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createPaidReadyBooking(t, token, 1)

	status, first := postMockPayment(t, token, booking.Code, dto.MockPaymentRequest{Result: "SUCCESS"})
	require.Equal(t, http.StatusOK, status, "error: %s", first.Error)
	require.NotNil(t, first.Data.PaidAt)

	// Expire the hold in the row: a PAID replay must not consult it.
	require.NoError(t, db.Model(&entity.Booking{}).Where("code = ?", booking.Code).
		Update("hold_expires_at", time.Now().UTC().Add(-time.Hour)).Error)

	status, failed := postMockPayment(t, token, booking.Code, dto.MockPaymentRequest{Result: "FAILED"})
	require.Equal(t, http.StatusOK, status, "error: %s", failed.Error)
	assert.Equal(t, "PAID", failed.Data.Status)
	assert.Equal(t, "PAID", failed.Data.PaymentStatus)
	assert.Equal(t, booking.TotalPriceCents, failed.Data.PaymentAmountCents)
	require.NotNil(t, failed.Data.PaidAt)
	assert.WithinDuration(t, *first.Data.PaidAt, *failed.Data.PaidAt, time.Second)

	status, again := postMockPayment(t, token, booking.Code, dto.MockPaymentRequest{Result: "SUCCESS"})
	require.Equal(t, http.StatusOK, status, "error: %s", again.Error)
	require.NotNil(t, again.Data.PaidAt)
	assert.WithinDuration(t, *first.Data.PaidAt, *again.Data.PaidAt, time.Second)

	row := bookingPaymentRow(t, bookingIDByCode(t, booking.Code))
	assert.Equal(t, entity.BookingStatusPaid, row.Status)
	assert.Equal(t, booking.TotalPriceCents, row.PaymentAmountCents)
	require.NotNil(t, row.PaidAt)
	assert.WithinDuration(t, *first.Data.PaidAt, *row.PaidAt, time.Second)
}

// TestMockPaymentRejectsPassengerMismatch verifies F6's gate: payment refused
// (409) when the roster does not exactly match the booked passenger count.
func TestMockPaymentRejectsPassengerMismatch(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createBookingForPassengers(t, token, 2)

	// No passengers yet.
	status, body := postMockPayment(t, token, booking.Code, dto.MockPaymentRequest{Result: "SUCCESS"})
	assert.Equal(t, http.StatusConflict, status, "error: %s", body.Error)

	// Partial roster (1 of 2) still mismatches.
	status, _ = postPassengers(t, token, booking.Code, dto.AddBookingPassengersRequest{Passengers: samplePassengers()[:1]})
	require.Equal(t, http.StatusOK, status)
	status, body = postMockPayment(t, token, booking.Code, dto.MockPaymentRequest{Result: "SUCCESS"})
	assert.Equal(t, http.StatusConflict, status, "error: %s", body.Error)

	row := bookingPaymentRow(t, bookingIDByCode(t, booking.Code))
	assert.Equal(t, entity.BookingStatusPendingPayment, row.Status)
	assert.Equal(t, entity.BookingPaymentStatusUnpaid, row.PaymentStatus)
}

// TestMockPaymentRejectsExpiredHold verifies payment after the 15-minute hold
// refused (409), for both simulated outcomes.
func TestMockPaymentRejectsExpiredHold(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createPaidReadyBooking(t, token, 1)

	require.NoError(t, db.Model(&entity.Booking{}).Where("code = ?", booking.Code).
		Update("hold_expires_at", time.Now().UTC().Add(-time.Minute)).Error)

	for _, result := range []string{"SUCCESS", "FAILED"} {
		status, body := postMockPayment(t, token, booking.Code, dto.MockPaymentRequest{Result: result})
		assert.Equal(t, http.StatusConflict, status, "result=%s error: %s", result, body.Error)
	}

	row := bookingPaymentRow(t, bookingIDByCode(t, booking.Code))
	assert.Equal(t, entity.BookingPaymentStatusUnpaid, row.PaymentStatus)
}

// TestMockPaymentOtherUserAndUnknownAre404 verifies another user cannot pay
// (or probe) a booking, and an unknown code is a 404.
func TestMockPaymentOtherUserAndUnknownAre404(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createPaidReadyBooking(t, token, 1)

	otherToken := loginSecondUser(t)
	status, _ := postMockPayment(t, otherToken, booking.Code, dto.MockPaymentRequest{Result: "SUCCESS"})
	assert.Equal(t, http.StatusNotFound, status)

	status, _ = postMockPayment(t, token, "NOSUCHCODE", dto.MockPaymentRequest{Result: "SUCCESS"})
	assert.Equal(t, http.StatusNotFound, status)

	row := bookingPaymentRow(t, bookingIDByCode(t, booking.Code))
	assert.Equal(t, entity.BookingPaymentStatusUnpaid, row.PaymentStatus)
}

// TestMockPaymentInvalidResult verifies an unknown simulated outcome is a 400.
func TestMockPaymentInvalidResult(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createPaidReadyBooking(t, token, 1)

	status, _ := postMockPayment(t, token, booking.Code, dto.MockPaymentRequest{Result: "PENDING"})
	assert.Equal(t, http.StatusBadRequest, status)

	row := bookingPaymentRow(t, bookingIDByCode(t, booking.Code))
	assert.Equal(t, entity.BookingPaymentStatusUnpaid, row.PaymentStatus)
}

// TestMockPaymentEmptyBodyUsesDefaultSuccess verifies a truly empty body
// (no JSON) still applies the default SUCCESS outcome.
func TestMockPaymentEmptyBodyUsesDefaultSuccess(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createPaidReadyBooking(t, token, 1)

	httpReq, err := http.NewRequest(http.MethodPost, "http://127.0.0.1:3000/api/bookings/"+booking.Code+"/payment/mock", strings.NewReader(""))
	require.NoError(t, err)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(httpReq)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	bytes, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	body := paymentBody{}
	require.NoError(t, json.Unmarshal(bytes, &body), "body: %s", string(bytes))
	require.Equal(t, http.StatusOK, res.StatusCode, "error: %s", body.Error)
	assert.Equal(t, "PAID", body.Data.PaymentStatus)
}

// TestMockPaymentRequiresAuth verifies unauthenticated calls are 401.
func TestMockPaymentRequiresAuth(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createPaidReadyBooking(t, token, 1)

	status, _ := postMockPayment(t, "", booking.Code, dto.MockPaymentRequest{Result: "SUCCESS"})
	assert.Equal(t, http.StatusUnauthorized, status)
}
