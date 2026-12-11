package repository

import (
	"context"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/column"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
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

// CreateBatch inserts the whole append in the caller's transaction, so a
// partial roster can never commit.
func (r *BookingPassengerRepositoryImpl) CreateBatch(ctx context.Context, db *gorm.DB, passengers *entity.BookingPassengerList) error {
	err := db.WithContext(ctx).Create(passengers).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*BookingPassengerRepositoryImpl).CreateBatch")
	}
	return nil
}

// ListByBookingID returns the roster in insertion order, which is how the
// caller appended it.
func (r *BookingPassengerRepositoryImpl) ListByBookingID(ctx context.Context, db *gorm.DB, rows *entity.BookingPassengerList, bookingID int64) error {
	query, arg := column.BookingID.Eq(bookingID)
	err := db.WithContext(ctx).Where(query, arg).Order(column.ID.Str()).Find(rows).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*BookingPassengerRepositoryImpl).ListByBookingID")
	}
	return nil
}

func (r *BookingPassengerRepositoryImpl) CountByBookingID(ctx context.Context, db *gorm.DB, count *int64, bookingID int64) error {
	query, arg := column.BookingID.Eq(bookingID)
	err := db.WithContext(ctx).Model(&entity.BookingPassenger{}).Where(query, arg).Count(count).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*BookingPassengerRepositoryImpl).CountByBookingID")
	}
	return nil
}
