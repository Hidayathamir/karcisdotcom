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

type ticketBody struct {
	Data  dto.GetETicketResponse `json:"data"`
	Error string                 `json:"error_message"`
}

func getETicket(t *testing.T, token, code string) (int, ticketBody) {
	t.Helper()

	httpReq, err := http.NewRequest(http.MethodGet, "http://127.0.0.1:3000/api/bookings/"+code+"/ticket", nil)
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
	body := ticketBody{}
	require.NoError(t, json.Unmarshal(bytes, &body), "body: %s", string(bytes))
	return res.StatusCode, body
}

// TestETicketIssuedAfterPayment verifies F8 happy path: a PAID booking returns
// the PNR, flight summary, passenger names, and a QR payload holding exactly
// the booking reference.
func TestETicketIssuedAfterPayment(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createPaidReadyBooking(t, token, 2)

	status, payBody := postMockPayment(t, token, booking.Code, dto.MockPaymentRequest{Result: "SUCCESS"})
	require.Equal(t, http.StatusOK, status, "error: %s", payBody.Error)

	status, body := getETicket(t, token, booking.Code)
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
	assert.Equal(t, booking.TotalPriceCents, body.Data.TotalPriceCents)
	require.NotNil(t, body.Data.PaidAt)
	assert.Equal(t, booking.Code, body.Data.QRPayload)
	require.Len(t, body.Data.Passengers, 2)
	assert.Equal(t, "Eko", body.Data.Passengers[0].FirstName)
	assert.Equal(t, "Khannedy", body.Data.Passengers[0].LastName)
	assert.Equal(t, "Sari", body.Data.Passengers[1].FirstName)
}

// TestETicketUnpaidBookingIsConflict verifies an unpaid booking (and one whose
// mock payment failed) cannot obtain a ticket or QR payload.
func TestETicketUnpaidBookingIsConflict(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createPaidReadyBooking(t, token, 1)

	status, body := getETicket(t, token, booking.Code)
	require.Equal(t, http.StatusConflict, status, "unpaid booking must not issue a ticket")
	assert.Empty(t, body.Data.Code)
	assert.Empty(t, body.Data.QRPayload)

	status, payBody := postMockPayment(t, token, booking.Code, dto.MockPaymentRequest{Result: "FAILED"})
	require.Equal(t, http.StatusOK, status, "error: %s", payBody.Error)

	status, body = getETicket(t, token, booking.Code)
	require.Equal(t, http.StatusConflict, status, "failed payment must not issue a ticket")
	assert.Empty(t, body.Data.QRPayload)
}

// TestETicketOtherUserAndUnknownAre404 verifies another user cannot read the
// ticket, and an unknown code is indistinguishable from it.
func TestETicketOtherUserAndUnknownAre404(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createPaidReadyBooking(t, token, 1)

	status, payBody := postMockPayment(t, token, booking.Code, dto.MockPaymentRequest{Result: "SUCCESS"})
	require.Equal(t, http.StatusOK, status, "error: %s", payBody.Error)

	otherToken := loginSecondUser(t)
	status, body := getETicket(t, otherToken, booking.Code)
	require.Equal(t, http.StatusNotFound, status, "another user's ticket must be a 404")
	assert.Empty(t, body.Data.QRPayload)

	status, body = getETicket(t, token, "ZZZZZZZZZZ")
	require.Equal(t, http.StatusNotFound, status, "unknown code must be a 404")
	assert.Empty(t, body.Data.QRPayload)
}
