package repository

import (
	"context"
	"net/http"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/column"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryFareClass.go -pkg=mock . FareClassRepository

type FareClassRepository interface {
	Create(ctx context.Context, db *gorm.DB, fareClass *entity.FareClass) error
	FindByID(ctx context.Context, db *gorm.DB, fareClass *entity.FareClass, id int64) error
	FindByScheduleID(ctx context.Context, db *gorm.DB, fareClasses *entity.FareClassList, scheduleID int64) error
	FindByScheduleAndCabin(ctx context.Context, db *gorm.DB, fareClass *entity.FareClass, scheduleID int64, cabinClass, fareBasisCode string) error
	FindAll(ctx context.Context, db *gorm.DB, fareClasses *entity.FareClassList) error
}

var _ FareClassRepository = &FareClassRepositoryImpl{}

type FareClassRepositoryImpl struct {
	Cfg *config.Config
}

func NewFareClassRepository(cfg *config.Config) *FareClassRepositoryImpl {
	return &FareClassRepositoryImpl{
		Cfg: cfg,
	}
}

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
