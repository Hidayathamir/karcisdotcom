package repository

import (
	"context"

	"github.com/Hidayathamir/karcisdotcom/internal/entity"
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
