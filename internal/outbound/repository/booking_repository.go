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
	// ListExpiredPendingHolds lists PENDING_PAYMENT bookings whose hold
	// expired at or before now, oldest first, capped at limit.
	ListExpiredPendingHolds(ctx context.Context, db *gorm.DB, rows *entity.BookingList, now time.Time, limit int) error
	// ExpirePendingHold claims one due hold: true means this call moved the
	// booking to EXPIRED, false means a concurrent transition already won.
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
