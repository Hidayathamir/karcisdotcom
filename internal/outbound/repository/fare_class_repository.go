package repository

import (
	"context"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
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
	// The reason the claim is atomic is because false then means the fare does
	// not have that many seats left (or no such fare), and no seats moved, so a
	// racing booking can never oversell.
	TryDecrementSeats(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) (bool, error)
	// The reason this only increments the counter is because the seats were
	// already deducted by the claim, so this gives previously claimed seats back
	// to the fare.
	ReturnSeats(ctx context.Context, db *gorm.DB, fareClassID int64, seats int) error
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
