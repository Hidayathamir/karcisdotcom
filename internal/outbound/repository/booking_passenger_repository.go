package repository

import (
	"context"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryBookingPassenger.go -pkg=mock . BookingPassengerRepository

type BookingPassengerRepository interface {
	CreateBatch(ctx context.Context, db *gorm.DB, passengers *entity.BookingPassengerList) error
	ListByBookingID(ctx context.Context, db *gorm.DB, rows *entity.BookingPassengerList, bookingID int64) error
	CountByBookingID(ctx context.Context, db *gorm.DB, count *int64, bookingID int64) error
}

var _ BookingPassengerRepository = &BookingPassengerRepositoryImpl{}

type BookingPassengerRepositoryImpl struct {
	Cfg *config.Config
}

func NewBookingPassengerRepository(cfg *config.Config) *BookingPassengerRepositoryImpl {
	return &BookingPassengerRepositoryImpl{
		Cfg: cfg,
	}
}
