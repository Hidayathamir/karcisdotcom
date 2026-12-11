package e2etest

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type orderListBody struct {
	Data  dto.ListOrdersResponse `json:"data"`
	Error string                 `json:"error_message"`
}

type orderBody struct {
	Data  dto.GetOrderResponse `json:"data"`
	Error string               `json:"error_message"`
}

func getOrders(t *testing.T, token, query string) (int, orderListBody) {
	t.Helper()

	url := "http://127.0.0.1:3000/api/orders"
	if query != "" {
		url += "?" + query
	}
	httpReq, err := http.NewRequest(http.MethodGet, url, nil)
	require.NoError(t, err)
	httpReq.Header.Set("Accept", "application/json")
	if token != "" {
		httpReq.Header.Set("Authorization", bearerToken(token))
	}

	res, err := http.DefaultClient.Do(httpReq)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	bytes, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	body := orderListBody{}
	require.NoError(t, json.Unmarshal(bytes, &body), "body: %s", string(bytes))
	return res.StatusCode, body
}

func getOrder(t *testing.T, token, code string) (int, orderBody) {
	t.Helper()

	httpReq, err := http.NewRequest(http.MethodGet, "http://127.0.0.1:3000/api/orders/"+code, nil)
	require.NoError(t, err)
	httpReq.Header.Set("Accept", "application/json")
	if token != "" {
		httpReq.Header.Set("Authorization", bearerToken(token))
	}

	res, err := http.DefaultClient.Do(httpReq)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	bytes, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	body := orderBody{}
	require.NoError(t, json.Unmarshal(bytes, &body), "body: %s", string(bytes))
	return res.StatusCode, body
}

// TestOrderListOwnOnlyAndPagination verifies F9 list acceptance: the caller
// sees only their own orders (newest first, paginated), and a status filter
// narrows the page to that lifecycle.
func TestOrderListOwnOnlyAndPagination(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	first := createPaidReadyBooking(t, token, 1)
	second := createBookingForPassengers(t, token, 1)

	status, body := getOrders(t, token, "")
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	require.Len(t, body.Data.Orders, 2)
	assert.Equal(t, second.Code, body.Data.Orders[0].Code)
	assert.Equal(t, first.Code, body.Data.Orders[1].Code)
	assert.Equal(t, "PENDING_PAYMENT", body.Data.Orders[0].Status)
	assert.Equal(t, "NOT_ISSUED", body.Data.Orders[0].TicketStatus)
	assert.Equal(t, int64(2), body.Data.TotalItem)
	assert.Equal(t, int64(1), body.Data.TotalPage)
	assert.Equal(t, 1, body.Data.Page)
	assert.Equal(t, 20, body.Data.Size)

	// Pay the first booking; the status filter must isolate each lifecycle.
	status, payBody := postMockPayment(t, token, first.Code, dto.MockPaymentRequest{Result: "SUCCESS"})
	require.Equal(t, http.StatusOK, status, "error: %s", payBody.Error)

	status, body = getOrders(t, token, "status=PAID")
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	require.Len(t, body.Data.Orders, 1)
	assert.Equal(t, first.Code, body.Data.Orders[0].Code)
	assert.Equal(t, "PAID", body.Data.Orders[0].Status)
	assert.Equal(t, "ISSUED", body.Data.Orders[0].TicketStatus)
	assert.Equal(t, first.Code, body.Data.Orders[0].QRPayload)
	assert.Equal(t, int64(1), body.Data.TotalItem)

	status, body = getOrders(t, token, "status=paid&page=1&size=1")
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	require.Len(t, body.Data.Orders, 1)
	assert.Equal(t, 1, body.Data.Size)

	status, body = getOrders(t, token, "status=PENDING_PAYMENT")
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	require.Len(t, body.Data.Orders, 1)
	assert.Equal(t, second.Code, body.Data.Orders[0].Code)

	// Invalid filter values are a 400, never a silently empty page.
	status, _ = getOrders(t, token, "status=REFUNDED")
	assert.Equal(t, http.StatusBadRequest, status)
	status, _ = getOrders(t, token, "page=abc")
	assert.Equal(t, http.StatusBadRequest, status)

	// Another user sees none of these orders.
	otherToken := loginSecondUser(t)
	status, body = getOrders(t, otherToken, "")
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	assert.Empty(t, body.Data.Orders)
	assert.Equal(t, int64(0), body.Data.TotalItem)
	assert.Equal(t, int64(0), body.Data.TotalPage)
}

// TestOrderDetailWithPassengers verifies F9 detail acceptance: flight,
// passengers, payment, and ticket status come back for the owner.
func TestOrderDetailWithPassengers(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createPaidReadyBooking(t, token, 2)

	status, payBody := postMockPayment(t, token, booking.Code, dto.MockPaymentRequest{Result: "SUCCESS"})
	require.Equal(t, http.StatusOK, status, "error: %s", payBody.Error)

	status, body := getOrder(t, token, booking.Code)
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)

	assert.Equal(t, booking.Code, body.Data.Code)
	assert.Equal(t, "PAID", body.Data.Status)
	assert.Equal(t, "PAID", body.Data.PaymentStatus)
	assert.Equal(t, booking.AirlineCode, body.Data.AirlineCode)
	assert.Equal(t, booking.FlightNumber, body.Data.FlightNumber)
	assert.Equal(t, booking.OriginCode, body.Data.OriginCode)
	assert.Equal(t, booking.DestinationCode, body.Data.DestinationCode)
	assert.True(t, booking.DepartureAt.Equal(body.Data.DepartureAt), "departure mismatch")
	assert.True(t, booking.ArrivalAt.Equal(body.Data.ArrivalAt), "arrival mismatch")
	assert.Equal(t, booking.CabinClass, body.Data.CabinClass)
	assert.Equal(t, booking.BasePriceCents, body.Data.BasePriceCents)
	assert.Equal(t, booking.TotalPerPassengerCents, body.Data.TotalPerPassengerCents)
	assert.Equal(t, booking.TotalPriceCents, body.Data.TotalPriceCents)
	assert.Equal(t, booking.TotalPriceCents, body.Data.PaymentAmountCents)
	require.NotNil(t, body.Data.PaidAt)
	assert.Equal(t, "ISSUED", body.Data.TicketStatus)
	assert.Equal(t, booking.Code, body.Data.QRPayload)
	require.Len(t, body.Data.Passengers, 2)
	assert.Equal(t, "Eko", body.Data.Passengers[0].FirstName)
	assert.Equal(t, "Sari", body.Data.Passengers[1].FirstName)
}

// TestOrderDetailUnpaidHasNoTicket verifies an unpaid order reports
// NOT_ISSUED with no QR payload, never a ticket.
func TestOrderDetailUnpaidHasNoTicket(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createPaidReadyBooking(t, token, 1)

	status, body := getOrder(t, token, booking.Code)
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	assert.Equal(t, "PENDING_PAYMENT", body.Data.Status)
	assert.Equal(t, "UNPAID", body.Data.PaymentStatus)
	assert.Equal(t, "NOT_ISSUED", body.Data.TicketStatus)
	assert.Empty(t, body.Data.QRPayload)
	assert.Nil(t, body.Data.PaidAt)
}

// TestOrderOtherUserAndUnknownAre404 verifies user A cannot read user B's
// order, and an unknown code is indistinguishable from it.
func TestOrderOtherUserAndUnknownAre404(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createPaidReadyBooking(t, token, 1)

	status, payBody := postMockPayment(t, token, booking.Code, dto.MockPaymentRequest{Result: "SUCCESS"})
	require.Equal(t, http.StatusOK, status, "error: %s", payBody.Error)

	otherToken := loginSecondUser(t)
	status, body := getOrder(t, otherToken, booking.Code)
	require.Equal(t, http.StatusNotFound, status, "another user's order must be a 404")
	assert.Empty(t, body.Data.Code)

	status, body = getOrder(t, token, "ZZZZZZZZZZ")
	require.Equal(t, http.StatusNotFound, status, "unknown code must be a 404")
	assert.Empty(t, body.Data.Code)
}
