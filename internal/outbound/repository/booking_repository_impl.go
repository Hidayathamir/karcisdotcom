package repository

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/column"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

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

func (r *BookingRepositoryImpl) ListByUserID(ctx context.Context, db *gorm.DB, rows *entity.BookingList, count *int64, userID int64, status string, page, size int) error {
	query := db.WithContext(ctx).Model(&entity.Booking{}).Where(column.UserID.Eq(userID))
	if status != "" {
		statusQuery, statusArg := column.Status.Eq(status)
		query = query.Where(statusQuery, statusArg)
	}
	if err := query.Count(count).Error; err != nil {
		return errkit.AddFuncName(err, "repository.(*BookingRepositoryImpl).ListByUserID")
	}

	offset := (page - 1) * size
	err := query.Order(column.CreatedAt.Str() + " DESC").Order(column.ID.Str() + " DESC").
		Limit(size).Offset(offset).Find(rows).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*BookingRepositoryImpl).ListByUserID")
	}
	return nil
}

// ListExpiredPendingHolds lists due PENDING_PAYMENT holds oldest first.
func (r *BookingRepositoryImpl) ListExpiredPendingHolds(ctx context.Context, db *gorm.DB, rows *entity.BookingList, now time.Time, limit int) error {
	statusQuery, statusArg := column.Status.Eq(string(entity.BookingStatusPendingPayment))
	err := db.WithContext(ctx).Model(&entity.Booking{}).
		Where(statusQuery, statusArg).
		Where(column.HoldExpiresAt.Str()+" <= ?", now).
		Order(column.HoldExpiresAt.Str()).Order(column.ID.Str()).
		Limit(limit).Find(rows).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*BookingRepositoryImpl).ListExpiredPendingHolds")
	}
	return nil
}

// ExpirePendingHold is the sweeper's claim: one conditional update moves a
// still-pending due booking to EXPIRED. RowsAffected 0 means a concurrent
// cancel/payment/sweeper already transitioned it, so the caller must not
// return its seats.
func (r *BookingRepositoryImpl) ExpirePendingHold(ctx context.Context, db *gorm.DB, bookingID int64, now time.Time) (bool, error) {
	idQuery, idArg := column.ID.Eq(bookingID)
	statusQuery, statusArg := column.Status.Eq(string(entity.BookingStatusPendingPayment))
	result := db.WithContext(ctx).Model(&entity.Booking{}).
		Where(idQuery, idArg).Where(statusQuery, statusArg).
		Where(column.HoldExpiresAt.Str()+" <= ?", now).
		Updates(map[string]any{
			column.Status.Str():      string(entity.BookingStatusExpired),
			column.CancelledAt.Str(): now,
		})
	if result.Error != nil {
		return false, errkit.AddFuncName(result.Error, "repository.(*BookingRepositoryImpl).ExpirePendingHold")
	}
	return result.RowsAffected > 0, nil
}
