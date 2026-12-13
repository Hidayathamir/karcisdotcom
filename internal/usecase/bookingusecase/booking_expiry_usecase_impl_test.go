package bookingusecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func dueBooking(id int64, fareID *int64, passengers int) entity.Booking {
	b := sampleOrderBooking()
	b.ID = id
	b.FareClassID = fareID
	b.PassengerCount = passengers
	return b
}

func TestExpireHolds_ExpiresAndReturnsSeatsOnce(t *testing.T) {
	u, bookingRepo, _, fareClassRepo, sqlMockDB := newBookingUsecaseWithFareClass(t)
	_ = fareClassRepo

	now := time.Now().UTC()
	fareID := int64(11)
	bookingRepo.ListExpiredPendingHoldsFunc = func(ctx context.Context, db *gorm.DB, rows *entity.BookingList, at time.Time, limit int) error {
		require.True(t, at.Equal(now))
		require.Equal(t, 100, limit)
		*rows = entity.BookingList{
			dueBooking(7, &fareID, 2),
			// The reason this fare is nil is because a legacy booking was
			// sold without a fare pin, so expiry returns no seats.
			dueBooking(8, nil, 1),
		}
		return nil
	}
	bookingRepo.ExpirePendingHoldFunc = func(ctx context.Context, db *gorm.DB, bookingID int64, at time.Time) (bool, error) {
		return true, nil
	}
	var returns []int
	fareClassRepo.ReturnSeatsFunc = func(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) error {
		require.Equal(t, int64(11), fareClassID)
		returns = append(returns, seats)
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()
	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	count, err := u.ExpireHolds(context.Background(), now, 100)
	require.NoError(t, err)
	assert.Equal(t, int64(2), count)
	assert.Equal(t, []int{2}, returns, "only the fare-bearing booking returns seats, exactly once")
}

func TestExpireHolds_ClaimLostReturnsNothing(t *testing.T) {
	u, bookingRepo, _, fareClassRepo, sqlMockDB := newBookingUsecaseWithFareClass(t)

	now := time.Now().UTC()
	fareID := int64(11)
	bookingRepo.ListExpiredPendingHoldsFunc = func(ctx context.Context, db *gorm.DB, rows *entity.BookingList, at time.Time, limit int) error {
		*rows = entity.BookingList{dueBooking(7, &fareID, 2)}
		return nil
	}
	// The reason this transition returns false is because a concurrent
	// cancel/payment (or sibling sweeper) already won, so the loser must not
	// return the seats again.
	bookingRepo.ExpirePendingHoldFunc = func(ctx context.Context, db *gorm.DB, bookingID int64, at time.Time) (bool, error) {
		return false, nil
	}
	fareClassRepo.ReturnSeatsFunc = func(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) error {
		t.Fatal("claim loser must not return seats (double return)")
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	count, err := u.ExpireHolds(context.Background(), now, 100)
	require.NoError(t, err)
	assert.Equal(t, int64(0), count)
}

func TestExpireHolds_OneFailureRollsBackOnlyThatBooking(t *testing.T) {
	u, bookingRepo, _, fareClassRepo, sqlMockDB := newBookingUsecaseWithFareClass(t)

	now := time.Now().UTC()
	fareID := int64(11)
	bookingRepo.ListExpiredPendingHoldsFunc = func(ctx context.Context, db *gorm.DB, rows *entity.BookingList, at time.Time, limit int) error {
		*rows = entity.BookingList{dueBooking(7, &fareID, 2), dueBooking(8, &fareID, 1)}
		return nil
	}
	bookingRepo.ExpirePendingHoldFunc = func(ctx context.Context, db *gorm.DB, bookingID int64, at time.Time) (bool, error) {
		return true, nil
	}
	calls := 0
	fareClassRepo.ReturnSeatsFunc = func(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) error {
		calls++
		if calls == 1 {
			return errors.New("fare row gone")
		}
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()
	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	count, err := u.ExpireHolds(context.Background(), now, 100)
	require.Error(t, err, "first per-booking failure surfaces after the batch")
	assert.Equal(t, int64(1), count, "second booking still expires")
	assert.Equal(t, 2, calls)
}

func TestExpireHolds_EmptyListStartsNoTransaction(t *testing.T) {
	u, bookingRepo, _, sqlMockDB := newBookingPassengerUsecase(t)

	bookingRepo.ListExpiredPendingHoldsFunc = func(ctx context.Context, db *gorm.DB, rows *entity.BookingList, at time.Time, limit int) error {
		*rows = entity.BookingList{}
		return nil
	}
	bookingRepo.ExpirePendingHoldFunc = func(ctx context.Context, db *gorm.DB, bookingID int64, at time.Time) (bool, error) {
		t.Fatal("must not claim when nothing is due")
		return false, nil
	}

	count, err := u.ExpireHolds(context.Background(), time.Now().UTC(), 100)
	require.NoError(t, err)
	assert.Equal(t, int64(0), count)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}
