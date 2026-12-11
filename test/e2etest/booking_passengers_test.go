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

type passengerBody struct {
	Data  dto.AddBookingPassengersResponse `json:"data"`
	Error string                           `json:"error_message"`
}

type passengerListBody struct {
	Data  dto.ListBookingPassengersResponse `json:"data"`
	Error string                            `json:"error_message"`
}

func doPassengersRequest(t *testing.T, method, url, token string, req *dto.AddBookingPassengersRequest) (int, []byte) {
	t.Helper()

	var reader *strings.Reader
	if req == nil {
		reader = strings.NewReader("")
	} else {
		bodyJSON, err := json.Marshal(req)
		require.NoError(t, err)
		reader = strings.NewReader(string(bodyJSON))
	}

	httpReq, err := http.NewRequest(method, url, reader)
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
	return res.StatusCode, bytes
}

func postPassengers(t *testing.T, token, code string, req dto.AddBookingPassengersRequest) (int, passengerBody) {
	t.Helper()

	status, bytes := doPassengersRequest(t, http.MethodPost, "http://127.0.0.1:3000/api/bookings/"+code+"/passengers", token, &req)
	body := passengerBody{}
	require.NoError(t, json.Unmarshal(bytes, &body), "body: %s", string(bytes))
	return status, body
}

func getPassengers(t *testing.T, token, code string) (int, passengerListBody) {
	t.Helper()

	status, bytes := doPassengersRequest(t, http.MethodGet, "http://127.0.0.1:3000/api/bookings/"+code+"/passengers", token, nil)
	body := passengerListBody{}
	require.NoError(t, json.Unmarshal(bytes, &body), "body: %s", string(bytes))
	return status, body
}

func createBookingForPassengers(t *testing.T, token string, passengers int) dto.CreateBookingResponse {
	t.Helper()

	applyFlightCatalogSeed(t)
	scheduleID := ga401ScheduleID(t)
	status, body := postBooking(t, token, dto.CreateBookingRequest{ScheduleID: scheduleID, PassengerCount: passengers})
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	return body.Data
}

func samplePassengers() []dto.BookingPassengerRequest {
	return []dto.BookingPassengerRequest{
		{Type: "ADULT", Title: "MR", FirstName: "Eko", LastName: "Khannedy", IDNumber: "3271010101800001"},
		{Type: "CHILD", Title: "MISS", FirstName: "Sari", LastName: "Khannedy"},
	}
}

// TestBookingPassengersAddAndList verifies F6 happy path: passengers attach
// to the owner's booking and list back in insertion order.
func TestBookingPassengersAddAndList(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createBookingForPassengers(t, token, 2)

	status, body := postPassengers(t, token, booking.Code, dto.AddBookingPassengersRequest{Passengers: samplePassengers()})
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)
	assert.Equal(t, booking.Code, body.Data.Code)
	assert.Equal(t, 2, body.Data.PassengerCount)
	require.Len(t, body.Data.Passengers, 2)
	assert.Equal(t, "ADULT", body.Data.Passengers[0].Type)
	assert.Equal(t, "Eko", body.Data.Passengers[0].FirstName)
	assert.Equal(t, "3271010101800001", body.Data.Passengers[0].IDNumber)
	assert.Equal(t, "CHILD", body.Data.Passengers[1].Type)
	assert.Equal(t, "Sari", body.Data.Passengers[1].FirstName)

	status, list := getPassengers(t, token, booking.Code)
	require.Equal(t, http.StatusOK, status, "error: %s", list.Error)
	assert.Equal(t, booking.Code, list.Data.Code)
	assert.Equal(t, 2, list.Data.PassengerCount)
	require.Len(t, list.Data.Passengers, 2)
	assert.Equal(t, body.Data.Passengers[0].ID, list.Data.Passengers[0].ID)
	assert.Equal(t, "CHILD", list.Data.Passengers[1].Type)

	var stored int64
	require.NoError(t, db.Model(&entity.BookingPassenger{}).
		Where("booking_id = ?", passengerBookingDBID(t, booking.Code)).Count(&stored).Error)
	assert.Equal(t, int64(2), stored)
}

func passengerBookingDBID(t *testing.T, code string) int64 {
	t.Helper()

	row := &entity.Booking{}
	require.NoError(t, db.Where("code = ?", code).First(row).Error)
	return row.ID
}

// TestBookingPassengersSecondAppendReturnsFullRoster verifies the response
// carries every stored passenger, not only the batch just appended.
func TestBookingPassengersSecondAppendReturnsFullRoster(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createBookingForPassengers(t, token, 2)

	status, first := postPassengers(t, token, booking.Code, dto.AddBookingPassengersRequest{Passengers: samplePassengers()[:1]})
	require.Equal(t, http.StatusOK, status, "error: %s", first.Error)
	require.Len(t, first.Data.Passengers, 1)

	status, second := postPassengers(t, token, booking.Code, dto.AddBookingPassengersRequest{Passengers: samplePassengers()[1:]})
	require.Equal(t, http.StatusOK, status, "error: %s", second.Error)
	require.Len(t, second.Data.Passengers, 2, "second append must return the full roster")
	assert.Equal(t, first.Data.Passengers[0].ID, second.Data.Passengers[0].ID)
	assert.Equal(t, "CHILD", second.Data.Passengers[1].Type)
}

// TestBookingPassengersConcurrentAppendsSerialize verifies two parallel
// appends racing for the last seat: exactly one wins, the other is a 409,
// and the roster never overruns the booking. Without the row lock both
// would pass the count check and both would insert.
func TestBookingPassengersConcurrentAppendsSerialize(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createBookingForPassengers(t, token, 2)

	status, seeded := postPassengers(t, token, booking.Code, dto.AddBookingPassengersRequest{Passengers: samplePassengers()[:1]})
	require.Equal(t, http.StatusOK, status, "error: %s", seeded.Error)

	type result struct {
		status int
		body   passengerBody
	}
	results := make(chan result, 2)
	for range 2 {
		go func() {
			st, body := postPassengers(t, token, booking.Code, dto.AddBookingPassengersRequest{Passengers: samplePassengers()[:1]})
			results <- result{status: st, body: body}
		}()
	}
	var conflicts, oks int
	for range 2 {
		r := <-results
		switch r.status {
		case http.StatusOK:
			oks++
		case http.StatusConflict:
			conflicts++
		default:
			t.Fatalf("unexpected status %d: %s", r.status, r.body.Error)
		}
	}
	// One seat remains, so exactly one racing append wins it.
	assert.Equal(t, 1, oks)
	assert.Equal(t, 1, conflicts)

	status, list := getPassengers(t, token, booking.Code)
	require.Equal(t, http.StatusOK, status, "error: %s", list.Error)
	require.Len(t, list.Data.Passengers, 2)
}

// TestBookingPassengersRejectOverCapacity verifies an append past the booked
// count is a 409 and commits nothing.
func TestBookingPassengersRejectOverCapacity(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createBookingForPassengers(t, token, 1)

	three := []dto.BookingPassengerRequest{
		{Type: "ADULT", Title: "MR", FirstName: "A", LastName: "B"},
		{Type: "ADULT", Title: "MR", FirstName: "C", LastName: "D"},
		{Type: "INFANT", Title: "MISS", FirstName: "E", LastName: "F"},
	}
	status, body := postPassengers(t, token, booking.Code, dto.AddBookingPassengersRequest{Passengers: three})
	assert.Equal(t, http.StatusConflict, status, "error: %s", body.Error)

	status, list := getPassengers(t, token, booking.Code)
	require.Equal(t, http.StatusOK, status, "error: %s", list.Error)
	require.NotNil(t, list.Data.Passengers)
	assert.Empty(t, list.Data.Passengers)
}

// TestBookingPassengersOtherUserIs404 verifies another user cannot add to or
// list a booking they do not own.
func TestBookingPassengersOtherUserIs404(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createBookingForPassengers(t, token, 1)

	otherToken := loginSecondUser(t)
	status, _ := postPassengers(t, otherToken, booking.Code, dto.AddBookingPassengersRequest{Passengers: samplePassengers()[:1]})
	assert.Equal(t, http.StatusNotFound, status)

	status, _ = getPassengers(t, otherToken, booking.Code)
	assert.Equal(t, http.StatusNotFound, status)
}

func loginSecondUser(t *testing.T) string {
	t.Helper()

	registerUser(t, "seconduser", defaultUserPassword, "Second User")
	return loginUser(t, "seconduser", defaultUserPassword)
}

// TestBookingPassengersInvalidType verifies an unknown passenger type, title,
// or blank name is a 400.
func TestBookingPassengersInvalidType(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createBookingForPassengers(t, token, 2)

	cases := []dto.AddBookingPassengersRequest{
		{Passengers: []dto.BookingPassengerRequest{{Type: "SENIOR", Title: "MR", FirstName: "A", LastName: "B"}}},
		{Passengers: []dto.BookingPassengerRequest{{Type: "ADULT", Title: "SIR", FirstName: "A", LastName: "B"}}},
		{Passengers: []dto.BookingPassengerRequest{{Type: "ADULT", Title: "MR", FirstName: "", LastName: "B"}}},
		{Passengers: []dto.BookingPassengerRequest{{Type: "ADULT", Title: "MR", FirstName: "A", LastName: "  "}}},
		{},
	}
	for _, req := range cases {
		status, _ := postPassengers(t, token, booking.Code, req)
		assert.Equal(t, http.StatusBadRequest, status, "req=%+v", req)
	}
}

// TestBookingPassengersUnknownBookingIs404 verifies an unknown code is a 404
// on both endpoints.
func TestBookingPassengersUnknownBookingIs404(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)

	status, _ := postPassengers(t, token, "NOSUCHCODE", dto.AddBookingPassengersRequest{Passengers: samplePassengers()[:1]})
	assert.Equal(t, http.StatusNotFound, status)

	status, _ = getPassengers(t, token, "NOSUCHCODE")
	assert.Equal(t, http.StatusNotFound, status)
}

// TestBookingPassengersRequiresAuth verifies unauthenticated calls are 401.
func TestBookingPassengersRequiresAuth(t *testing.T) {
	ClearAll()
	token, _ := loginAndGetDefaultUser(t)
	booking := createBookingForPassengers(t, token, 1)

	status, _ := postPassengers(t, "", booking.Code, dto.AddBookingPassengersRequest{Passengers: samplePassengers()[:1]})
	assert.Equal(t, http.StatusUnauthorized, status)

	status, _ = getPassengers(t, "", booking.Code)
	assert.Equal(t, http.StatusUnauthorized, status)
}
