package e2etest

import (
	"encoding/json"
	"fmt"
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

type bookingBody struct {
	Data  dto.CreateBookingResponse `json:"data"`
	Error string                    `json:"error_message"`
}

func postBooking(t *testing.T, token string, req dto.CreateBookingRequest) (int, bookingBody) {
	t.Helper()

	bodyJSON, err := json.Marshal(req)
	require.NoError(t, err)

	httpReq, err := http.NewRequest(http.MethodPost, "http://127.0.0.1:3000/api/bookings", strings.NewReader(string(bodyJSON)))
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

	body := bookingBody{}
	require.NoError(t, json.Unmarshal(bytes, &body), "body: %s", string(bytes))
	return res.StatusCode, body
}

func firstFareClassID(t *testing.T, scheduleID int64, cabinClass string) int64 {
	t.Helper()

	fare := &entity.FareClass{}
	require.NoError(t, db.Where("schedule_id = ?", scheduleID).Where("cabin_class = ?", cabinClass).First(fare).Error)
	return fare.ID
}

// TestBookingCreateWithPriceHold verifies F5 acceptance: an authenticated
// user creates a PENDING_PAYMENT booking with a generated code, a ~15 minute
// hold expiry, and fare/flight/passenger values snapshotted in the row.
func TestBookingCreateWithPriceHold(t *testing.T) {
	ClearAll()
	applyFlightCatalogSeed(t)
	scheduleID := ga401ScheduleID(t)

	token, user := loginAndGetDefaultUser(t)

	before := time.Now().UTC()
	status, body := postBooking(t, token, dto.CreateBookingRequest{
		ScheduleID: scheduleID, PassengerCount: 2,
	})
	after := time.Now().UTC()
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)

	assert.NotEmpty(t, body.Data.Code)
	assert.Equal(t, user.ID, body.Data.UserID)
	assert.Equal(t, scheduleID, body.Data.ScheduleID)
	assert.Equal(t, "GA401", body.Data.FlightNumber)
	assert.Equal(t, "CGK", body.Data.OriginCode)
	assert.Equal(t, "DPS", body.Data.DestinationCode)
	assert.Equal(t, "ECONOMY", body.Data.CabinClass)
	assert.Equal(t, "PENDING_PAYMENT", body.Data.Status)
	assert.Equal(t, 2, body.Data.PassengerCount)
	assert.Equal(t, int64(850000), body.Data.BasePriceCents)
	assert.Equal(t, int64(120000), body.Data.TaxCents)
	assert.Equal(t, int64(35000), body.Data.FeeCents)
	assert.Equal(t, body.Data.BasePriceCents+body.Data.TaxCents+body.Data.FeeCents, body.Data.TotalPerPassengerCents)
	assert.Equal(t, body.Data.TotalPerPassengerCents*2, body.Data.TotalPriceCents)
	assert.False(t, body.Data.HoldExpiresAt.Before(before.Add(14*time.Minute)))
	assert.False(t, body.Data.HoldExpiresAt.After(after.Add(16*time.Minute)))

	// The snapshot is persisted, not just returned.
	row := &entity.Booking{}
	require.NoError(t, db.Where("code = ?", body.Data.Code).First(row).Error)
	assert.Equal(t, string(entity.BookingStatusPendingPayment), string(row.Status))
	assert.Equal(t, user.ID, row.UserID)
	assert.Equal(t, int64(850000), row.BasePriceCents)
	assert.Equal(t, body.Data.TotalPriceCents, row.TotalPriceCents)
	assert.Equal(t, 2, row.PassengerCount)
	// The persisted row reloads with a wall-clock reading, while the HTTP
	// response carries the in-memory time (with its monotonic reading), so
	// compare instants truncated to the precision JSON carries.
	assert.WithinDuration(t, body.Data.HoldExpiresAt, row.HoldExpiresAt, time.Second)
}

// TestBookingCreateByFareClassID verifies a booking can pin one fare basis:
// the snapshot comes from that fare row, even when another cabin is named.
func TestBookingCreateByFareClassID(t *testing.T) {
	ClearAll()
	applyFlightCatalogSeed(t)
	scheduleID := ga401ScheduleID(t)
	fareID := firstFareClassID(t, scheduleID, "BUSINESS")

	token, _ := loginAndGetDefaultUser(t)

	status, body := postBooking(t, token, dto.CreateBookingRequest{
		ScheduleID: scheduleID, FareClassID: fareID, CabinClass: "ECONOMY", PassengerCount: 1,
	})
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	assert.Equal(t, "BUSINESS", body.Data.CabinClass)
	require.NotNil(t, body.Data.FareClassID)
	assert.Equal(t, fareID, *body.Data.FareClassID)
	assert.Equal(t, int64(2450000), body.Data.BasePriceCents)
	assert.Equal(t, body.Data.TotalPerPassengerCents, body.Data.TotalPriceCents)
}

// TestBookingCreateUnknownScheduleOrFare verifies F5 acceptance: booking
// fails (404) when the schedule or the named fare does not exist.
func TestBookingCreateUnknownScheduleOrFare(t *testing.T) {
	ClearAll()
	applyFlightCatalogSeed(t)
	scheduleID := ga401ScheduleID(t)

	token, _ := loginAndGetDefaultUser(t)

	status, _ := postBooking(t, token, dto.CreateBookingRequest{ScheduleID: 999999999, PassengerCount: 1})
	assert.Equal(t, http.StatusNotFound, status)

	status, _ = postBooking(t, token, dto.CreateBookingRequest{ScheduleID: scheduleID, FareClassID: 999999999, PassengerCount: 1})
	assert.Equal(t, http.StatusNotFound, status)

	status, _ = postBooking(t, token, dto.CreateBookingRequest{ScheduleID: scheduleID, CabinClass: "FIRST", PassengerCount: 1})
	assert.Equal(t, http.StatusNotFound, status)
}

// TestBookingCreateRequiresAuth verifies an unauthenticated caller is rejected.
func TestBookingCreateRequiresAuth(t *testing.T) {
	ClearAll()
	applyFlightCatalogSeed(t)
	scheduleID := ga401ScheduleID(t)

	status, _ := postBooking(t, "", dto.CreateBookingRequest{ScheduleID: scheduleID, PassengerCount: 1})
	assert.Equal(t, http.StatusUnauthorized, status)
}

// TestBookingCreateInvalidInput verifies malformed input is a 400.
func TestBookingCreateInvalidInput(t *testing.T) {
	ClearAll()
	applyFlightCatalogSeed(t)
	scheduleID := ga401ScheduleID(t)

	token, _ := loginAndGetDefaultUser(t)

	for _, req := range []dto.CreateBookingRequest{
		{ScheduleID: 0},
		{ScheduleID: scheduleID, PassengerCount: 10},
		{ScheduleID: scheduleID, CabinClass: "bogus"},
	} {
		status, _ := postBooking(t, token, req)
		assert.Equal(t, http.StatusBadRequest, status, "req=%+v", req)
	}
}

// TestBookingCreateNotEnoughSeats verifies a fare that cannot seat the party
// is a 409, not a booking.
func TestBookingCreateNotEnoughSeats(t *testing.T) {
	ClearAll()
	applyFlightCatalogSeed(t)
	scheduleID := ga401ScheduleID(t)

	token, _ := loginAndGetDefaultUser(t)

	// BUSINESS has 8 seeded seats; 9 passengers cannot be held.
	status, _ := postBooking(t, token, dto.CreateBookingRequest{
		ScheduleID: scheduleID, CabinClass: "BUSINESS", PassengerCount: 9,
	})
	assert.Equal(t, http.StatusConflict, status)
}

// TestBookingCreateIgnoresBodyUserID verifies the booking always belongs to
// the authenticated user, never to a user_id named in the body.
func TestBookingCreateIgnoresBodyUserID(t *testing.T) {
	ClearAll()
	applyFlightCatalogSeed(t)
	scheduleID := ga401ScheduleID(t)

	token, user := loginAndGetDefaultUser(t)

	status, body := postBooking(t, token, dto.CreateBookingRequest{
		UserID: user.ID + 100000, ScheduleID: scheduleID, PassengerCount: 1,
	})
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	assert.Equal(t, user.ID, body.Data.UserID)

	other := &entity.Booking{}
	err := db.Where("code = ? AND user_id = ?", body.Data.Code, user.ID+100000).First(other).Error
	assert.Error(t, err, fmt.Sprintf("booking %s for impostor user must not exist", body.Data.Code))
}
