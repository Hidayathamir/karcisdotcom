package e2etest

import (
	"context"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/dependency_injection"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/internal/usecase/bookingusecase"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestBookingConcurrentLastSeatsNoOversell is the real-Postgres proof for
// the seat inventory race: with 2 seats left, 10 concurrent single-seat
// creates must yield exactly 2 successes and 8 conflicts, and the stored
// counter must end at 0 (never negative, never fictional).
func TestBookingConcurrentLastSeatsNoOversell(t *testing.T) {
	ClearAll()
	applyFlightCatalogSeed(t)
	scheduleID := ga401ScheduleID(t)
	fareID := firstFareClassID(t, scheduleID, "ECONOMY")

	require.NoError(t, db.Model(&entity.FareClass{}).Where("id = ?", fareID).
		UpdateColumn("seats_left", 2).Error)

	token, _ := loginAndGetDefaultUser(t)

	const attempts = 10
	statuses := make([]int, attempts)
	var wg sync.WaitGroup
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(slot int) {
			defer wg.Done()
			status, _ := postBooking(t, token, dto.CreateBookingRequest{
				ScheduleID: scheduleID, FareClassID: fareID, PassengerCount: 1,
			})
			statuses[slot] = status
		}(i)
	}
	wg.Wait()

	ok, conflict := 0, 0
	for _, status := range statuses {
		switch status {
		case http.StatusOK:
			ok++
		case http.StatusConflict:
			conflict++
		}
	}
	assert.Equal(t, 2, ok, "statuses: %v", statuses)
	assert.Equal(t, attempts-2, conflict, "statuses: %v", statuses)

	fare := &entity.FareClass{}
	require.NoError(t, db.Where("id = ?", fareID).First(fare).Error)
	assert.Equal(t, 0, fare.SeatsLeft, "counter ends at zero, never negative")
}

// TestBookingCancelReturnsSeats proves an unpaid cancel gives its claimed
// seats back exactly once: after cancel the fare can sell the seat again,
// and a second cancel (409) does not inflate the counter.
func TestBookingCancelReturnsSeats(t *testing.T) {
	ClearAll()
	applyFlightCatalogSeed(t)
	scheduleID := ga401ScheduleID(t)
	fareID := firstFareClassID(t, scheduleID, "ECONOMY")

	require.NoError(t, db.Model(&entity.FareClass{}).Where("id = ?", fareID).
		UpdateColumn("seats_left", 1).Error)

	token, _ := loginAndGetDefaultUser(t)

	status, body := postBooking(t, token, dto.CreateBookingRequest{
		ScheduleID: scheduleID, FareClassID: fareID, PassengerCount: 1,
	})
	require.Equal(t, http.StatusOK, status, "error: %s", body.Error)

	fare := &entity.FareClass{}
	require.NoError(t, db.Where("id = ?", fareID).First(fare).Error)
	require.Equal(t, 0, fare.SeatsLeft)

	status, _ = postCancel(t, token, body.Data.Code, "e2e seat return")
	require.Equal(t, http.StatusOK, status)

	require.NoError(t, db.Where("id = ?", fareID).First(fare).Error)
	assert.Equal(t, 1, fare.SeatsLeft, "unpaid cancel returns the claimed seat")

	status, _ = postCancel(t, token, body.Data.Code, "again")
	require.Equal(t, http.StatusConflict, status)

	require.NoError(t, db.Where("id = ?", fareID).First(fare).Error)
	assert.Equal(t, 1, fare.SeatsLeft, "second cancel must not double-return")
}

// TestBookingUsecaseConcurrentLastSeatsRealPostgres is the database-level
// proof behind the HTTP tests above: it drives the real usecase and
// repositories against Postgres (no HTTP server needed), so the atomic
// conditional decrement — not sqlmock — decides the race. It also proves
// cancel and hold-expiry return seats exactly once against the real DB.
func TestBookingUsecaseConcurrentLastSeatsRealPostgres(t *testing.T) {
	ClearAll()
	applyFlightCatalogSeed(t)
	scheduleID := ga401ScheduleID(t)
	fareID := firstFareClassID(t, scheduleID, "ECONOMY")

	user := &entity.User{Username: "seatracer", Password: "x", Name: "Seat Racer", Email: "seatracer@example.com"}
	require.NoError(t, db.Create(user).Error)
	seatFare := &entity.FareClass{}
	require.NoError(t, db.Where("id = ?", fareID).First(seatFare).Error)
	_ = seatFare
	require.NoError(t, db.Model(&entity.FareClass{}).Where("id = ?", fareID).UpdateColumn("seats_left", 2).Error)

	repos := dependency_injection.SetupRepositories(cfg)
	usecase := bookingusecase.NewBookingUsecase(cfg, db, repos.BookingRepository, repos.FlightFareRepository, repos.BookingPassengerRepository, repos.FareClassRepository)

	const attempts = 10
	type outcome struct {
		code string
		err  error
	}
	results := make([]outcome, attempts)
	var wg sync.WaitGroup
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(slot int) {
			defer wg.Done()
			res, err := usecase.Create(context.Background(), dto.CreateBookingRequest{
				UserID: user.ID, ScheduleID: scheduleID, FareClassID: fareID, PassengerCount: 1,
			})
			results[slot] = outcome{code: res.Code, err: err}
		}(i)
	}
	wg.Wait()

	okCount, codes := 0, []string{}
	for _, r := range results {
		if r.err == nil {
			okCount++
			codes = append(codes, r.code)
			continue
		}
		require.Equal(t, http.StatusConflict, errkit.GetHTTPError(r.err).HTTPCode, "losers must be 409, got %v", r.err)
	}
	require.Equal(t, 2, okCount, "exactly the 2 available seats sell")
	require.Len(t, codes, 2)

	fare := &entity.FareClass{}
	require.NoError(t, db.Where("id = ?", fareID).First(fare).Error)
	require.Equal(t, 0, fare.SeatsLeft, "counter ends at 0, never negative")

	// Cancel one winner: seat returns. Second cancel: 409, no double return.
	_, err := usecase.CancelBooking(context.Background(), dto.CancelBookingRequest{UserID: user.ID, Code: codes[0], Reason: "e2e"})
	require.NoError(t, err)
	require.NoError(t, db.Where("id = ?", fareID).First(fare).Error)
	require.Equal(t, 1, fare.SeatsLeft)

	_, err = usecase.CancelBooking(context.Background(), dto.CancelBookingRequest{UserID: user.ID, Code: codes[0], Reason: "again"})
	require.Error(t, err)
	require.NoError(t, db.Where("id = ?", fareID).First(fare).Error)
	require.Equal(t, 1, fare.SeatsLeft, "second cancel must not double-return")

	// Expire the other winner's hold: sweeper moves it to EXPIRED and
	// returns its seat; a second sweep changes nothing.
	require.NoError(t, db.Model(&entity.Booking{}).Where("code = ?", codes[1]).
		UpdateColumn("hold_expires_at", time.Now().UTC().Add(-time.Minute)).Error)

	expired, err := usecase.ExpireHolds(context.Background(), time.Now().UTC(), 100)
	require.NoError(t, err)
	require.Equal(t, int64(1), expired)

	row := &entity.Booking{}
	require.NoError(t, db.Where("code = ?", codes[1]).First(row).Error)
	require.Equal(t, entity.BookingStatusExpired, row.Status)
	require.NoError(t, db.Where("id = ?", fareID).First(fare).Error)
	require.Equal(t, 2, fare.SeatsLeft, "expiry returns the held seat")

	expired, err = usecase.ExpireHolds(context.Background(), time.Now().UTC(), 100)
	require.NoError(t, err)
	require.Equal(t, int64(0), expired)
	require.NoError(t, db.Where("id = ?", fareID).First(fare).Error)
	require.Equal(t, 2, fare.SeatsLeft, "second sweep must not double-return")
}
