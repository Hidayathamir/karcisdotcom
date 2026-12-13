package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryBooking.go -pkg=mock . BookingRepository

type BookingRepository interface {
	Create(ctx context.Context, db *gorm.DB, booking *entity.Booking) error
	Update(ctx context.Context, db *gorm.DB, booking *entity.Booking) error
	FindByCode(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string) error
	FindByCodeAndUserID(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error
	FindByCodeAndUserIDForUpdate(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error
	ListByUserID(ctx context.Context, db *gorm.DB, rows *entity.BookingList, count *int64, userID int64, status string, page, size int) error
	// The reason this query is limited to PENDING_PAYMENT bookings whose hold
	// expired at or before now is because the sweeper must only touch holds a
	// real expiry makes due, oldest first and capped at limit.
	ListExpiredPendingHolds(ctx context.Context, db *gorm.DB, rows *entity.BookingList, now time.Time, limit int) error
	// The reason this returns a bool is because true means this call moved the
	// booking to EXPIRED, while false means a concurrent transition already won
	// and the caller must not return seats.
	ExpirePendingHold(ctx context.Context, db *gorm.DB, bookingID int64, now time.Time) (bool, error)
}

var _ BookingRepository = &BookingRepositoryImpl{}

type BookingRepositoryImpl struct {
	Cfg *config.Config
}

func NewBookingRepository(cfg *config.Config) *BookingRepositoryImpl {
	return &BookingRepositoryImpl{
		Cfg: cfg,
	}
}
