package repository

import (
	"context"
	"errors"
	"net/http"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/column"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

//go:generate moq -out=../../mock/MockRepositoryBooking.go -pkg=mock . BookingRepository

type BookingRepository interface {
	Create(ctx context.Context, db *gorm.DB, booking *entity.Booking) error
	Update(ctx context.Context, db *gorm.DB, booking *entity.Booking) error
	FindByCode(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string) error
	FindByCodeAndUserID(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error
	FindByCodeAndUserIDForUpdate(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error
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

func (r *BookingRepositoryImpl) Create(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
	err := db.WithContext(ctx).Create(booking).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*BookingRepositoryImpl).Create")
	}
	return nil
}

func (r *BookingRepositoryImpl) Update(ctx context.Context, db *gorm.DB, booking *entity.Booking) error {
	err := db.WithContext(ctx).Save(booking).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*BookingRepositoryImpl).Update")
	}
	return nil
}

func (r *BookingRepositoryImpl) FindByCode(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string) error {
	err := db.WithContext(ctx).Where(column.Code.Eq(code)).Take(booking).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*BookingRepositoryImpl).FindByCode")
	}
	return nil
}

// FindByCodeAndUserID scopes the lookup to the owner: another user's booking
// is indistinguishable from a missing one. Only a missing row is a 404;
// other errors stay 5xx so infra failures are not masked as not-found.
func (r *BookingRepositoryImpl) FindByCodeAndUserID(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
	err := db.WithContext(ctx).Where(column.Code.Eq(code)).Where(column.UserID.Eq(userID)).Take(booking).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*BookingRepositoryImpl).FindByCodeAndUserID")
	}
	return nil
}

// FindByCodeAndUserIDForUpdate is FindByCodeAndUserID under SELECT ... FOR
// UPDATE. The caller must run it inside a transaction so a concurrent append
// to the same booking serializes on the booking row lock.
func (r *BookingRepositoryImpl) FindByCodeAndUserIDForUpdate(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
	err := db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where(column.Code.Eq(code)).Where(column.UserID.Eq(userID)).Take(booking).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*BookingRepositoryImpl).FindByCodeAndUserIDForUpdate")
	}
	return nil
}
