package repository

import (
	"context"
	"net/http"

	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/column"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"gorm.io/gorm"
)

func (r *FareClassRepositoryImpl) Create(ctx context.Context, db *gorm.DB, fareClass *entity.FareClass) error {
	err := db.WithContext(ctx).Create(fareClass).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*FareClassRepositoryImpl).Create")
	}
	return nil
}

func (r *FareClassRepositoryImpl) FindByID(ctx context.Context, db *gorm.DB, fareClass *entity.FareClass, id int64) error {
	err := db.WithContext(ctx).Where(column.ID.Eq(id)).Take(fareClass).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*FareClassRepositoryImpl).FindByID")
	}
	return nil
}

func (r *FareClassRepositoryImpl) FindByScheduleID(ctx context.Context, db *gorm.DB, fareClasses *entity.FareClassList, scheduleID int64) error {
	err := db.WithContext(ctx).
		Where(column.ScheduleID.Eq(scheduleID)).
		Order(column.CreatedAt.Str()).
		Find(fareClasses).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*FareClassRepositoryImpl).FindByScheduleID")
	}
	return nil
}

func (r *FareClassRepositoryImpl) FindByScheduleAndCabin(ctx context.Context, db *gorm.DB, fareClass *entity.FareClass, scheduleID int64, cabinClass, fareBasisCode string) error {
	sq, sv := column.ScheduleID.Eq(scheduleID)
	cq, cv := column.CabinClass.Eq(cabinClass)
	fq, fv := column.FareBasisCode.Eq(fareBasisCode)
	err := db.WithContext(ctx).Where(sq, sv).Where(cq, cv).Where(fq, fv).Take(fareClass).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*FareClassRepositoryImpl).FindByScheduleAndCabin")
	}
	return nil
}

func (r *FareClassRepositoryImpl) FindAll(ctx context.Context, db *gorm.DB, fareClasses *entity.FareClassList) error {
	err := db.WithContext(ctx).Order(column.CreatedAt.Str()).Find(fareClasses).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*FareClassRepositoryImpl).FindAll")
	}
	return nil
}

// TryDecrementSeats claims seats with one conditional update: Postgres
// serializes writers on the fare row and rechecks seats_left >= seats on
// the newest version, so concurrent claims cannot oversell. RowsAffected 0
// (sold out or missing fare) reports false with a nil error.
func (r *FareClassRepositoryImpl) TryDecrementSeats(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) (bool, error) {
	idQuery, idArg := column.ID.Eq(fareClassID)
	seatQuery := column.SeatsLeft.Str() + " >= ?"
	result := db.WithContext(ctx).Model(&entity.FareClass{}).
		Where(idQuery, idArg).Where(seatQuery, seats).
		UpdateColumn(column.SeatsLeft.Str(), gorm.Expr(column.SeatsLeft.Str()+" - ?", seats))
	if result.Error != nil {
		return false, errkit.AddFuncName(result.Error, "repository.(*FareClassRepositoryImpl).TryDecrementSeats")
	}
	return result.RowsAffected > 0, nil
}

// ReturnSeats gives claimed seats back. The caller guarantees exactly-once
// (it runs in the transaction that wins the booking's exit transition);
// fares have no capacity column, so no upper bound is enforced here. A
// missing or soft-deleted fare is a no-op: the seats are gone with the fare,
// and failing would wedge cancel/expiry for that booking forever (a wedged
// oldest-first sweeper batch starves every later booking).
func (r *FareClassRepositoryImpl) ReturnSeats(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) error {
	idQuery, idArg := column.ID.Eq(fareClassID)
	result := db.WithContext(ctx).Model(&entity.FareClass{}).
		Where(idQuery, idArg).
		UpdateColumn(column.SeatsLeft.Str(), gorm.Expr(column.SeatsLeft.Str()+" + ?", seats))
	if result.Error != nil {
		return errkit.AddFuncName(result.Error, "repository.(*FareClassRepositoryImpl).ReturnSeats")
	}
	return nil
}
