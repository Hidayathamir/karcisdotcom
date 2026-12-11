package e2etest

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type cancelBody struct {
	Data  dto.CancelBookingResponse `json:"data"`
	Error string                    `json:"error_message"`
}

func postCancel(t *testing.T, token, code, reason string) (int, cancelBody) {
	t.Helper()

	bodyJSON, err := json.Marshal(dto.CancelBookingRequest{Reason: reason})
	require.NoError(t, err)

	httpReq, err := http.NewRequest(http.MethodPost, "http://127.0.0.1:3000/api/orders/"+code+"/cancel", strings.NewReader(string(bodyJSON)))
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
	body := cancelBody{}
	require.NoError(t, json.Unmarshal(bytes, &body), "body: %s", string(bytes))
	return res.StatusCode, body
}

func bookingCancelRow(t *testing.T, code string) entity.Booking {
	t.Helper()

	var row entity.Booking
	require.NoError(t, db.Where("code = ?", code).First(&row).Error)
	return row
}

// TestCancelUnpaidBookingBecomesCancelled verifies an unpaid order becomes
// CANCELLED with no refund, and the e-ticket stays unavailable (409).
func TestCancelUnpaidBookingBecomesCancelled(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createPaidReadyBooking(t, token, 1)

	status, body := postCancel(t, token, booking.Code, "plans changed")
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)

	assert.Equal(t, booking.Code, body.Data.Code)
	assert.Equal(t, "CANCELLED", body.Data.Status)
	assert.Equal(t, "UNPAID", body.Data.PaymentStatus)
	assert.Equal(t, "plans changed", body.Data.CancelReason)
	assert.NotEmpty(t, body.Data.CancelledAt)
	assert.Equal(t, int64(0), body.Data.RefundAmountCents)
	assert.Empty(t, body.Data.RefundedAt)

	row := bookingCancelRow(t, booking.Code)
	assert.Equal(t, entity.BookingStatusCancelled, row.Status)
	assert.Equal(t, entity.BookingPaymentStatusUnpaid, row.PaymentStatus)
	require.NotNil(t, row.CancelledAt)
	assert.Equal(t, int64(0), row.RefundAmountCents)

	// The e-ticket gate still refuses: no ticket, no QR.
	status, _ = getETicket(t, token, booking.Code)
	assert.Equal(t, http.StatusConflict, status)

	// Order detail reports the invalidated ticket, and a second cancel is 409.
	status, order := getOrder(t, token, booking.Code)
	require.Equal(t, http.StatusOK, status, "error: %s", order.Error)
	assert.Equal(t, "CANCELLED", order.Data.Status)
	assert.Equal(t, "INVALIDATED", order.Data.TicketStatus)
	assert.Empty(t, order.Data.QRPayload)

	status, body = postCancel(t, token, booking.Code, "again")
	assert.Equal(t, http.StatusConflict, status, "second cancel must be a 409")
	assert.Empty(t, body.Data.Code)
}

// TestCancelPaidBookingRefunds verifies a paid order becomes REFUNDED with
// the full snapshot total as the mock refund, the ticket is invalidated,
// and further payment attempts are refused.
func TestCancelPaidBookingRefunds(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createPaidReadyBooking(t, token, 1)

	status, payBody := postMockPayment(t, token, booking.Code, dto.MockPaymentRequest{Result: "SUCCESS"})
	require.Equal(t, http.StatusOK, status, "error: %s", payBody.Error)

	status, ticket0 := getETicket(t, token, booking.Code)
	require.Equal(t, http.StatusOK, status, "error: %s", ticket0.Error)
	assert.Equal(t, booking.Code, ticket0.Data.QRPayload)

	status, body := postCancel(t, token, booking.Code, "flight cancelled by airline")
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)

	assert.Equal(t, booking.Code, body.Data.Code)
	assert.Equal(t, "REFUNDED", body.Data.Status)
	assert.Equal(t, "REFUNDED", body.Data.PaymentStatus)
	assert.Equal(t, "flight cancelled by airline", body.Data.CancelReason)
	assert.Equal(t, booking.TotalPriceCents, body.Data.RefundAmountCents)
	assert.NotEmpty(t, body.Data.CancelledAt)
	assert.NotEmpty(t, body.Data.RefundedAt)

	row := bookingCancelRow(t, booking.Code)
	assert.Equal(t, entity.BookingStatusRefunded, row.Status)
	assert.Equal(t, entity.BookingPaymentStatusRefunded, row.PaymentStatus)
	assert.Equal(t, booking.TotalPriceCents, row.RefundAmountCents)
	require.NotNil(t, row.RefundedAt)
	require.NotNil(t, row.PaidAt)

	// The e-ticket/QR is invalidated by the cancel.
	status, _ = getETicket(t, token, booking.Code)
	assert.Equal(t, http.StatusConflict, status)

	// A repeat payment on the refunded booking is refused, never re-paid.
	status, payBody = postMockPayment(t, token, booking.Code, dto.MockPaymentRequest{Result: "SUCCESS"})
	assert.Equal(t, http.StatusConflict, status, "payment after refund must be a 409")
	assert.Empty(t, payBody.Data.Code)

	// A second cancel on the refunded path is a 409 too.
	status, body = postCancel(t, token, booking.Code, "again")
	assert.Equal(t, http.StatusConflict, status, "second cancel must be a 409")
	assert.Empty(t, body.Data.Code)
}

// TestCancelInvalidAndOtherUserAreErrors verifies a blank reason is a 400,
// another user's order is a 404 and stays unmodified, and an unknown code
// is indistinguishable from it.
func TestCancelInvalidAndOtherUserAreErrors(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createPaidReadyBooking(t, token, 1)

	status, _ := postCancel(t, token, booking.Code, "   ")
	assert.Equal(t, http.StatusBadRequest, status, "blank reason must be a 400")
	status, _ = postCancel(t, token, booking.Code, "")
	assert.Equal(t, http.StatusBadRequest, status, "missing reason must be a 400")

	otherToken := loginSecondUser(t)
	status, body := postCancel(t, otherToken, booking.Code, "not mine")
	assert.Equal(t, http.StatusNotFound, status, "another user's cancel must be a 404")
	assert.Empty(t, body.Data.Code)

	status, body = postCancel(t, token, "ZZZZZZZZZZ", "nope")
	assert.Equal(t, http.StatusNotFound, status, "unknown code must be a 404")
	assert.Empty(t, body.Data.Code)

	// None of the rejected cancels touched the row.
	row := bookingCancelRow(t, booking.Code)
	assert.Equal(t, entity.BookingStatusPendingPayment, row.Status)
	assert.Empty(t, row.CancelReason)
}

// TestCancelOrderListFilter verifies a cancelled/refunded order shows under
// its new lifecycle filter and disappears from the old one.
func TestCancelOrderListFilter(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createPaidReadyBooking(t, token, 1)

	status, body := postCancel(t, token, booking.Code, "no longer needed")
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)

	status, list := getOrders(t, token, "status=CANCELLED")
	require.Equal(t, http.StatusOK, status, "error: %s", list.Error)
	require.Len(t, list.Data.Orders, 1)
	assert.Equal(t, booking.Code, list.Data.Orders[0].Code)
	assert.Equal(t, "CANCELLED", list.Data.Orders[0].Status)
	assert.Equal(t, "INVALIDATED", list.Data.Orders[0].TicketStatus)

	status, list = getOrders(t, token, "status=PENDING_PAYMENT")
	require.Equal(t, http.StatusOK, status, "error: %s", list.Error)
	assert.Empty(t, list.Data.Orders)
}

// TestCancelFailedPaymentKeepsFailedStatus verifies a booking whose mock
// payment failed cancels as CANCELLED while keeping the FAILED payment
// status, and a second cancel is still a 409.
func TestCancelFailedPaymentKeepsFailedStatus(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createPaidReadyBooking(t, token, 1)

	status, payBody := postMockPayment(t, token, booking.Code, dto.MockPaymentRequest{Result: "FAILED"})
	require.Equal(t, http.StatusOK, status, "error: %s", payBody.Error)
	assert.Equal(t, "FAILED", payBody.Data.PaymentStatus)

	status, body := postCancel(t, token, booking.Code, "gave up")
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	assert.Equal(t, "CANCELLED", body.Data.Status)
	assert.Equal(t, "FAILED", body.Data.PaymentStatus)
	assert.Equal(t, int64(0), body.Data.RefundAmountCents)
	assert.Empty(t, body.Data.RefundedAt)

	row := bookingCancelRow(t, booking.Code)
	assert.Equal(t, entity.BookingStatusCancelled, row.Status)
	assert.Equal(t, entity.BookingPaymentStatusFailed, row.PaymentStatus)

	status, body = postCancel(t, token, booking.Code, "again")
	assert.Equal(t, http.StatusConflict, status)
	assert.Empty(t, body.Data.Code)
}
