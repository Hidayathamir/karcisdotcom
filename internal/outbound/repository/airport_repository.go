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

//go:generate moq -out=../../mock/MockRepositoryAirport.go -pkg=mock . AirportRepository

type AirportRepository interface {
	Create(ctx context.Context, db *gorm.DB, airport *entity.Airport) error
	FindByID(ctx context.Context, db *gorm.DB, airport *entity.Airport, id int64) error
	FindByCode(ctx context.Context, db *gorm.DB, airport *entity.Airport, code string) error
	FindAll(ctx context.Context, db *gorm.DB, airports *entity.AirportList) error
}

var _ AirportRepository = &AirportRepositoryImpl{}

type AirportRepositoryImpl struct {
	Cfg *config.Config
}

func NewAirportRepository(cfg *config.Config) *AirportRepositoryImpl {
	return &AirportRepositoryImpl{
		Cfg: cfg,
	}
}

func (r *AirportRepositoryImpl) Create(ctx context.Context, db *gorm.DB, airport *entity.Airport) error {
	err := db.WithContext(ctx).Create(airport).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*AirportRepositoryImpl).Create")
	}
	return nil
}

func (r *AirportRepositoryImpl) FindByID(ctx context.Context, db *gorm.DB, airport *entity.Airport, id int64) error {
	err := db.WithContext(ctx).Where(column.ID.Eq(id)).Take(airport).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*AirportRepositoryImpl).FindByID")
	}
	return nil
}

func (r *AirportRepositoryImpl) FindByCode(ctx context.Context, db *gorm.DB, airport *entity.Airport, code string) error {
	err := db.WithContext(ctx).Where(column.Code.Eq(code)).Take(airport).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*AirportRepositoryImpl).FindByCode")
	}
	return nil
}

func (r *AirportRepositoryImpl) FindAll(ctx context.Context, db *gorm.DB, airports *entity.AirportList) error {
	err := db.WithContext(ctx).Order(column.CreatedAt.Str()).Find(airports).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*AirportRepositoryImpl).FindAll")
	}
	return nil
}
