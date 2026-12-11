package e2etest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type flightFareBody struct {
	Data  dto.FlightFareResponse `json:"data"`
	Error string                 `json:"error_message"`
}

func getFare(t *testing.T, scheduleID int64, params url.Values) (int, flightFareBody) {
	t.Helper()

	path := fmt.Sprintf("http://127.0.0.1:3000/api/flights/%d/fare", scheduleID)
	if params != nil && params.Encode() != "" {
		path += "?" + params.Encode()
	}

	req, err := http.NewRequest(http.MethodGet, path, nil)
	require.NoError(t, err)
	req.Header.Set("Accept", "application/json")

	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	bytes, err := io.ReadAll(res.Body)
	require.NoError(t, err)

	var body flightFareBody
	require.NoError(t, json.Unmarshal(bytes, &body), "body: %s", string(bytes))
	return res.StatusCode, body
}

func ga401ScheduleID(t *testing.T) int64 {
	t.Helper()

	schedule := &entity.FlightSchedule{}
	departure, err := time.Parse(time.RFC3339, "2026-12-20T08:00:00+07:00")
	require.NoError(t, err)
	require.NoError(t, db.Where("flight_number = ?", "GA401").Where("departure_at = ?", departure.In(time.UTC)).First(schedule).Error)
	return schedule.ID
}

// TestFlightFareTotals verifies F4 acceptance: the detail totals equal
// (base + taxes + fees) times the passenger count, and baggage, refundable
// and seats-left are reported.
func TestFlightFareTotals(t *testing.T) {
	applyFlightCatalogSeed(t)
	scheduleID := ga401ScheduleID(t)

	params := url.Values{}
	params.Set("date", "2026-12-20")
	params.Set("passengers", "2")

	status, body := getFare(t, scheduleID, params)
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)

	assert.Equal(t, scheduleID, body.Data.ScheduleID)
	assert.Equal(t, "GA401", body.Data.FlightNumber)
	assert.Equal(t, "CGK", body.Data.OriginCode)
	assert.Equal(t, "DPS", body.Data.DestinationCode)
	assert.Equal(t, "ECONOMY", body.Data.CabinClass)
	assert.Equal(t, "2026-12-20", body.Data.Date)
	assert.Equal(t, 2, body.Data.Passengers)
	assert.Equal(t, body.Data.BasePriceCents+body.Data.TaxCents+body.Data.FeeCents, body.Data.TotalPerPassengerCents)
	assert.Equal(t, body.Data.TotalPerPassengerCents*2, body.Data.TotalPriceCents)
	assert.Equal(t, int64(850000), body.Data.BasePriceCents)
	assert.Equal(t, int64(120000), body.Data.TaxCents)
	assert.Equal(t, int64(35000), body.Data.FeeCents)
	assert.Equal(t, 20.0, body.Data.BaggageAllowanceKg)
	assert.True(t, body.Data.Refundable)
	assert.Equal(t, 42, body.Data.SeatsLeft)

	// Default cabin/date-less lookup still prices the same fare.
	status, body = getFare(t, scheduleID, url.Values{"passengers": {"1"}})
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	assert.Equal(t, body.Data.TotalPerPassengerCents, body.Data.TotalPriceCents)
}

// TestFlightFareNotFound verifies an unknown schedule is a 404.
func TestFlightFareNotFound(t *testing.T) {
	applyFlightCatalogSeed(t)

	status, _ := getFare(t, 999999999, url.Values{"date": {"2026-12-20"}})
	assert.Equal(t, http.StatusNotFound, status)
}

// TestFlightFareInvalidInput verifies malformed input is a 400.
func TestFlightFareInvalidInput(t *testing.T) {
	applyFlightCatalogSeed(t)
	scheduleID := ga401ScheduleID(t)

	for _, params := range []url.Values{
		{"date": {"bogus"}},
		{"passengers": {"abc"}},
		{"cabin_class": {"bogus"}},
	} {
		status, _ := getFare(t, scheduleID, params)
		assert.Equal(t, http.StatusBadRequest, status, "params=%s", params.Encode())
	}

	status, _ := getFare(t, 0, url.Values{"date": {"2026-12-20"}})
	assert.Equal(t, http.StatusBadRequest, status)

	// Conflicting date aliases are rejected.
	status, _ = getFare(t, scheduleID, url.Values{"date": {"2026-12-20"}, "departure_date": {"2026-12-21"}})
	assert.Equal(t, http.StatusBadRequest, status)

	// A non-numeric schedule id is rejected by the controller.
	req, err := http.NewRequest(http.MethodGet, "http://127.0.0.1:3000/api/flights/abc/fare", nil)
	require.NoError(t, err)
	req.Header.Set("Accept", "application/json")
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
}

// TestFlightFareDateAlias verifies departure_date works as the date alias.
func TestFlightFareDateAlias(t *testing.T) {
	applyFlightCatalogSeed(t)
	scheduleID := ga401ScheduleID(t)

	status, body := getFare(t, scheduleID, url.Values{"departure_date": {"2026-12-20"}, "passengers": {"2"}})
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	assert.Equal(t, "2026-12-20", body.Data.Date)
	assert.Equal(t, body.Data.TotalPerPassengerCents*2, body.Data.TotalPriceCents)
}

// TestFlightFareSeatsBelowPassengers verifies the detail view still returns
// the fare (with its mock seats left) when fewer seats remain than the
// passenger count — booking rejects that later, pricing does not hide it.
func TestFlightFareSeatsBelowPassengers(t *testing.T) {
	applyFlightCatalogSeed(t)
	scheduleID := ga401ScheduleID(t)

	// BUSINESS has 8 seeded seats; asking for 9 must still price the fare.
	status, body := getFare(t, scheduleID, url.Values{"date": {"2026-12-20"}, "cabin_class": {"BUSINESS"}, "passengers": {"9"}})
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	assert.Equal(t, "BUSINESS", body.Data.CabinClass)
	assert.Equal(t, 8, body.Data.SeatsLeft)
	assert.Equal(t, body.Data.BasePriceCents+body.Data.TaxCents+body.Data.FeeCents, body.Data.TotalPerPassengerCents)
	assert.Equal(t, body.Data.TotalPerPassengerCents*9, body.Data.TotalPriceCents)
}
