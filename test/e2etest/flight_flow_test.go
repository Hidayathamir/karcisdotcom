package e2etest

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFlightFlowEndToEnd verifies the full F11 journey in one test:
// search -> fare -> booking -> passengers -> mock payment -> e-ticket QR ->
// order detail -> cancel/refund, asserting the state at every step.
func TestFlightFlowEndToEnd(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	applyFlightCatalogSeed(t)

	// 1. Search: the seeded GA401 CGK->DPS flight is offered priced.
	searchParams := url.Values{}
	searchParams.Set("origin", "CGK")
	searchParams.Set("destination", "DPS")
	searchParams.Set("departure_date", "2026-12-20")
	searchParams.Set("passengers", "2")

	status, searchBody := searchFlights(t, searchParams)
	require.Equal(t, http.StatusOK, status, "error: %s", searchBody.Error)
	require.NotEmpty(t, searchBody.Data.Flights, "search must offer the seeded flight")

	var flight dto.FlightSearchItem
	for _, f := range searchBody.Data.Flights {
		if f.FlightNumber == "GA401" {
			flight = f
			break
		}
	}
	require.NotZero(t, flight.ScheduleID, "GA401 must appear in search results: %+v", searchBody.Data.Flights)

	// 2. Fare detail: breakdown matches the search price.
	status, fareBody := getFare(t, flight.ScheduleID, url.Values{"passengers": []string{"2"}})
	require.Equal(t, http.StatusOK, status, "error: %s", fareBody.Error)
	assert.Equal(t, flight.BasePriceCents, fareBody.Data.BasePriceCents)
	assert.Equal(t, fareBody.Data.BasePriceCents+fareBody.Data.TaxCents+fareBody.Data.FeeCents, fareBody.Data.TotalPerPassengerCents)
	assert.Equal(t, fareBody.Data.TotalPerPassengerCents*2, fareBody.Data.TotalPriceCents)
	assert.Equal(t, 2, fareBody.Data.Passengers)

	// 3. Booking: PENDING_PAYMENT with the fare snapshot and a hold.
	status, bookingBody := postBooking(t, token, dto.CreateBookingRequest{
		ScheduleID: flight.ScheduleID, PassengerCount: 2,
	})
	require.Equal(t, http.StatusOK, status, "error: %s", bookingBody.Error)
	booking := bookingBody.Data
	assert.Equal(t, "PENDING_PAYMENT", booking.Status)
	assert.Equal(t, fareBody.Data.TotalPriceCents, booking.TotalPriceCents)
	assert.NotEmpty(t, booking.Code)

	// 4. Passengers: the exact roster the payment gate requires.
	status, passengerResp := postPassengers(t, token, booking.Code, dto.AddBookingPassengersRequest{Passengers: samplePassengers()})
	require.Equal(t, http.StatusOK, status, "error: %s", passengerResp.Error)
	require.Len(t, passengerResp.Data.Passengers, 2)

	// 5. Mock payment: settles PAID on both lifecycles.
	status, payResp := postMockPayment(t, token, booking.Code, dto.MockPaymentRequest{Result: "SUCCESS"})
	require.Equal(t, http.StatusOK, status, "error: %s", payResp.Error)
	assert.Equal(t, "PAID", payResp.Data.Status)
	assert.Equal(t, "PAID", payResp.Data.PaymentStatus)
	assert.Equal(t, booking.TotalPriceCents, payResp.Data.PaymentAmountCents)

	// 6. E-ticket: issued only now, QR payload is the booking reference.
	status, ticketResp := getETicket(t, token, booking.Code)
	require.Equal(t, http.StatusOK, status, "error: %s", ticketResp.Error)
	assert.Equal(t, booking.Code, ticketResp.Data.Code)
	assert.Equal(t, booking.Code, ticketResp.Data.QRPayload)
	require.Len(t, ticketResp.Data.Passengers, 2)
	assert.Equal(t, "Eko", ticketResp.Data.Passengers[0].FirstName)

	// 7. Order detail: PAID with an issued ticket.
	status, orderResp := getOrder(t, token, booking.Code)
	require.Equal(t, http.StatusOK, status, "error: %s", orderResp.Error)
	assert.Equal(t, "PAID", orderResp.Data.Status)
	assert.Equal(t, "ISSUED", orderResp.Data.TicketStatus)
	assert.Equal(t, booking.Code, orderResp.Data.QRPayload)

	// 8. Cancel: paid order refunds in full and the ticket is invalidated.
	status, cancelResp := postCancel(t, token, booking.Code, "plans changed")
	require.Equal(t, http.StatusOK, status, "error: %s", cancelResp.Error)
	assert.Equal(t, "REFUNDED", cancelResp.Data.Status)
	assert.Equal(t, "REFUNDED", cancelResp.Data.PaymentStatus)
	assert.Equal(t, booking.TotalPriceCents, cancelResp.Data.RefundAmountCents)
	assert.NotEmpty(t, cancelResp.Data.RefundedAt)

	status, _ = getETicket(t, token, booking.Code)
	assert.Equal(t, http.StatusConflict, status, "cancel must invalidate the e-ticket")

	status, orderResp = getOrder(t, token, booking.Code)
	require.Equal(t, http.StatusOK, status, "error: %s", orderResp.Error)
	assert.Equal(t, "REFUNDED", orderResp.Data.Status)
	assert.Equal(t, "INVALIDATED", orderResp.Data.TicketStatus)
	assert.Empty(t, orderResp.Data.QRPayload)
}
