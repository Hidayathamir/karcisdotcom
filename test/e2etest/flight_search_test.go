package e2etest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/inbound/http/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type flightSearchBody struct {
	Paging *response.PageMetadata   `json:"paging"`
	Data   dto.FlightSearchResponse `json:"data"`
	Error  string                   `json:"error_message"`
}

// seedExtraFlights inserts two extra CGK->DPS flights on 2026-12-20 with
// distinct price, duration and departure, plus ECONOMY fares in two price
// tiers, so sort/pagination assertions have more than one row to order.
// TR900 (07:30+07, short, cheap) sorts first by departure/duration and is
// the cheapest; TR901 (18:00+07, long, pricey) sorts last everywhere.
// Departures stay >= 07:00 local: the search day window is the UTC calendar
// day, and a pre-07:00 +07 departure falls on the previous UTC day.
func seedExtraFlights(t *testing.T) {
	t.Helper()

	const sql = `
insert into flight_schedules (airline_code, flight_number, origin_code, destination_code, departure_at, arrival_at)
values ('GA', 'TR900', 'CGK', 'DPS', '2026-12-20 07:30:00+07', '2026-12-20 09:00:00+08'),
       ('GA', 'TR901', 'CGK', 'DPS', '2026-12-20 18:00:00+07', '2026-12-20 23:00:00+08')
on conflict do nothing;

insert into fare_classes (schedule_id, cabin_class, fare_basis_code, base_price_cents, tax_cents, fee_cents, baggage_allowance_kg, refundable, seats_left)
select fs.id, 'ECONOMY', 'Y', 500000, 50000, 10000, 20, true, 30
from flight_schedules fs where fs.flight_number = 'TR900'
on conflict do nothing;

insert into fare_classes (schedule_id, cabin_class, fare_basis_code, base_price_cents, tax_cents, fee_cents, baggage_allowance_kg, refundable, seats_left)
select fs.id, 'ECONOMY', 'Y', 1500000, 150000, 50000, 20, true, 30
from flight_schedules fs where fs.flight_number = 'TR901'
on conflict do nothing;
`
	require.NoError(t, db.Exec(sql).Error)
}

func searchFlights(t *testing.T, params url.Values) (int, flightSearchBody) {
	t.Helper()

	req, err := http.NewRequest(http.MethodGet, "http://127.0.0.1:3000/api/flights/search?"+params.Encode(), nil)
	require.NoError(t, err)
	req.Header.Set("Accept", "application/json")

	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	bytes, err := io.ReadAll(res.Body)
	require.NoError(t, err)

	var body flightSearchBody
	require.NoError(t, json.Unmarshal(bytes, &body), "body: %s", string(bytes))
	return res.StatusCode, body
}

// TestFlightSearchOneWayValidRoute verifies F3 acceptance: a valid seeded
// route (CGK→DPS on 2026-12-20) returns the seeded GA401 flight priced in
// ECONOMY, with totals scaled by the passenger count.
func TestFlightSearchOneWayValidRoute(t *testing.T) {
	applyFlightCatalogSeed(t)

	params := url.Values{}
	params.Set("origin", "CGK")
	params.Set("destination", "DPS")
	params.Set("departure_date", "2026-12-20")
	params.Set("passengers", "2")

	status, body := searchFlights(t, params)
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	require.NotEmpty(t, body.Data.Flights)

	found := false
	for _, f := range body.Data.Flights {
		assert.Equal(t, "ECONOMY", f.CabinClass)
		assert.Equal(t, f.BasePriceCents+f.TaxCents+f.FeeCents, f.PriceCents)
		assert.Equal(t, f.PriceCents*2, f.TotalPriceCents)
		assert.Greater(t, f.DurationMinutes, int64(0))
		if f.FlightNumber == "GA401" {
			found = true
			assert.Equal(t, "GA", f.AirlineCode)
			assert.Equal(t, "CGK", f.OriginCode)
			assert.Equal(t, "DPS", f.DestinationCode)
		}
	}
	assert.True(t, found, "expected seeded GA401 in results: %+v", body.Data.Flights)
	assert.Equal(t, int64(len(body.Data.Flights)), body.Data.TotalItem)
	assert.Equal(t, 2, body.Data.Passengers)
	require.NotNil(t, body.Paging)
	assert.Equal(t, body.Data.Page, body.Paging.Page)
}

// TestFlightSearchUnknownRouteReturnsEmpty verifies F3 acceptance: an
// unknown route returns 200 with an empty list, not an error.
func TestFlightSearchUnknownRouteReturnsEmpty(t *testing.T) {
	applyFlightCatalogSeed(t)

	params := url.Values{}
	params.Set("origin", "XXX")
	params.Set("destination", "YYY")
	params.Set("departure_date", "2026-12-20")

	status, body := searchFlights(t, params)
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	assert.Empty(t, body.Data.Flights)
	assert.Equal(t, int64(0), body.Data.TotalItem)
}

// TestFlightSearchRoundTrip verifies round-trip search returns return legs
// on the swapped route for the return date.
func TestFlightSearchRoundTrip(t *testing.T) {
	applyFlightCatalogSeed(t)

	params := url.Values{}
	params.Set("origin", "CGK")
	params.Set("destination", "DPS")
	params.Set("departure_date", "2026-12-20")
	params.Set("return_date", "2026-12-20")

	status, body := searchFlights(t, params)
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	require.NotEmpty(t, body.Data.Flights, "outbound GA401 expected")
	require.NotEmpty(t, body.Data.ReturnFlights, "return GA402 expected")

	foundReturn := false
	for _, f := range body.Data.ReturnFlights {
		assert.Equal(t, "DPS", f.OriginCode)
		assert.Equal(t, "CGK", f.DestinationCode)
		if f.FlightNumber == "GA402" {
			foundReturn = true
		}
	}
	assert.True(t, foundReturn, "expected seeded GA402 return: %+v", body.Data.ReturnFlights)
	assert.Equal(t, "2026-12-20", body.Data.ReturnDate)
	require.NotNil(t, body.Data.ReturnTotalItem)
	require.NotNil(t, body.Data.ReturnTotalPage)
	assert.Equal(t, int64(1), *body.Data.ReturnTotalItem)
	assert.Equal(t, int64(1), *body.Data.ReturnTotalPage)
}

// TestFlightSearchSortAndPagination verifies sort by price/duration/
// departure orders every returned row, and pagination windows partition the
// result set without skips or duplicates (deterministic order).
func TestFlightSearchSortAndPagination(t *testing.T) {
	applyFlightCatalogSeed(t)
	seedExtraFlights(t)

	search := func(params url.Values) dto.FlightSearchResponse {
		params.Set("origin", "CGK")
		params.Set("destination", "DPS")
		params.Set("departure_date", "2026-12-20")
		status, body := searchFlights(t, params)
		require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
		return body.Data
	}

	// Default page size returns the whole seeded route: GA401 + TR900 + TR901.
	all := search(url.Values{})
	require.GreaterOrEqual(t, all.TotalItem, int64(3), "expected >=3 flights (GA401, TR900, TR901): %+v", all.Flights)
	require.GreaterOrEqual(t, len(all.Flights), 3)
	assert.Equal(t, all.TotalItem, int64(len(all.Flights)))

	byNumber := map[string]dto.FlightSearchItem{}
	for _, f := range all.Flights {
		byNumber[f.FlightNumber] = f
	}
	require.Contains(t, byNumber, "GA401")
	require.Contains(t, byNumber, "TR900")
	require.Contains(t, byNumber, "TR901")

	// Price: TR900 (560k) < GA401 (1005k) < TR901 (1700k).
	price := search(url.Values{"sort": {"price"}})
	assert.Equal(t, "price", price.Sort)
	assert.Equal(t, "TR900", price.Flights[0].FlightNumber)
	assert.Equal(t, "TR901", price.Flights[len(price.Flights)-1].FlightNumber)
	for _, f := range price.Flights {
		assert.LessOrEqual(t, price.Flights[0].PriceCents, f.PriceCents)
	}
	for i := 1; i < len(price.Flights); i++ {
		assert.LessOrEqual(t, price.Flights[i-1].PriceCents, price.Flights[i].PriceCents)
	}

	// Duration: TR900 (30m) < GA401 (115m) < TR901 (240m).
	duration := search(url.Values{"sort": {"duration"}})
	assert.Equal(t, "duration", duration.Sort)
	assert.Equal(t, "TR900", duration.Flights[0].FlightNumber)
	assert.Equal(t, "TR901", duration.Flights[len(duration.Flights)-1].FlightNumber)
	for i := 1; i < len(duration.Flights); i++ {
		assert.LessOrEqual(t, duration.Flights[i-1].DurationMinutes, duration.Flights[i].DurationMinutes)
	}

	// Departure: TR900 07:30 < GA401 08:00 < TR901 18:00 (+07).
	departure := search(url.Values{"sort": {"departure"}})
	assert.Equal(t, "departure", departure.Sort)
	assert.Equal(t, "TR900", departure.Flights[0].FlightNumber)
	assert.Equal(t, "TR901", departure.Flights[len(departure.Flights)-1].FlightNumber)
	for i := 1; i < len(departure.Flights); i++ {
		assert.False(t, departure.Flights[i].DepartureAt.Before(departure.Flights[i-1].DepartureAt))
	}

	// Pagination: size=1 pages partition the full set exactly once. Walk pages
	// until the accumulated distinct schedules cover the total.
	seen := map[int64]bool{}
	for page := 1; len(seen) < int(departure.TotalItem) && page <= 100; page++ {
		p := search(url.Values{"sort": {"departure"}, "page": {fmt.Sprint(page)}, "size": {"1"}})
		assert.Equal(t, page, p.Page)
		require.Len(t, p.Flights, 1, "page %d", page)
		assert.False(t, seen[p.Flights[0].ScheduleID], "schedule %d repeated across pages", p.Flights[0].ScheduleID)
		seen[p.Flights[0].ScheduleID] = true
		assert.Equal(t, departure.Flights[page-1].ScheduleID, p.Flights[0].ScheduleID, "page %d vs full order", page)
	}
	assert.Len(t, seen, int(departure.TotalItem))
}

// TestFlightSearchSeatsAndCaseInsensitivity verifies fares with fewer seats
// than the passenger count are not offered, and lowercase query values are
// accepted.
func TestFlightSearchSeatsAndCaseInsensitivity(t *testing.T) {
	applyFlightCatalogSeed(t)

	// BUSINESS has 8 seeded seats: 9 passengers must get an empty list.
	params := url.Values{}
	params.Set("origin", "cgk")
	params.Set("destination", "dps")
	params.Set("departure_date", "2026-12-20")
	params.Set("cabin_class", "business")
	params.Set("passengers", "9")
	status, body := searchFlights(t, params)
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	assert.Empty(t, body.Data.Flights, "BUSINESS (8 seats) must not be offered to 9 passengers")
	assert.Equal(t, "BUSINESS", body.Data.CabinClass)

	// Same cabin with 1 passenger returns the seeded GA401 BUSINESS fare.
	params.Set("passengers", "1")
	status, body = searchFlights(t, params)
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	require.NotEmpty(t, body.Data.Flights)
	assert.Equal(t, "BUSINESS", body.Data.Flights[0].CabinClass)
}

// TestFlightSearchInvalidInput verifies malformed input is a 400, while a
// missing required parameter is also a 400 (not a 500).
func TestFlightSearchInvalidInput(t *testing.T) {
	cases := []url.Values{
		func() url.Values {
			v := url.Values{}
			v.Set("origin", "CGK")
			v.Set("destination", "DPS")
			v.Set("departure_date", "bogus")
			return v
		}(),
		func() url.Values {
			v := url.Values{}
			v.Set("origin", "CGK")
			v.Set("destination", "CGK")
			v.Set("departure_date", "2026-12-20")
			return v
		}(),
		func() url.Values {
			v := url.Values{}
			v.Set("origin", "CGK")
			v.Set("destination", "DPS")
			v.Set("departure_date", "2026-12-20")
			v.Set("return_date", "2026-12-19")
			return v
		}(),
		func() url.Values {
			v := url.Values{}
			v.Set("destination", "DPS")
			v.Set("departure_date", "2026-12-20")
			return v
		}(),
		func() url.Values {
			v := url.Values{}
			v.Set("origin", "CGK")
			v.Set("destination", "DPS")
			v.Set("departure_date", "2026-12-20")
			v.Set("passengers", "abc")
			return v
		}(),
	}
	for i, params := range cases {
		status, _ := searchFlights(t, params)
		assert.Equal(t, http.StatusBadRequest, status, "case %d params=%s", i, params.Encode())
	}
}
