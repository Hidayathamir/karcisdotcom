package repository

import (
	"context"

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
