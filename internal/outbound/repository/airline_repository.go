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

//go:generate moq -out=../../mock/MockRepositoryAirline.go -pkg=mock . AirlineRepository

type AirlineRepository interface {
	Create(ctx context.Context, db *gorm.DB, airline *entity.Airline) error
	FindByID(ctx context.Context, db *gorm.DB, airline *entity.Airline, id int64) error
	FindByCode(ctx context.Context, db *gorm.DB, airline *entity.Airline, code string) error
	FindAll(ctx context.Context, db *gorm.DB, airlines *entity.AirlineList) error
}

var _ AirlineRepository = &AirlineRepositoryImpl{}

type AirlineRepositoryImpl struct {
	Cfg *config.Config
}

func NewAirlineRepository(cfg *config.Config) *AirlineRepositoryImpl {
	return &AirlineRepositoryImpl{
		Cfg: cfg,
	}
}

func (r *AirlineRepositoryImpl) Create(ctx context.Context, db *gorm.DB, airline *entity.Airline) error {
	err := db.WithContext(ctx).Create(airline).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*AirlineRepositoryImpl).Create")
	}
	return nil
}

func (r *AirlineRepositoryImpl) FindByID(ctx context.Context, db *gorm.DB, airline *entity.Airline, id int64) error {
	err := db.WithContext(ctx).Where(column.ID.Eq(id)).Take(airline).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*AirlineRepositoryImpl).FindByID")
	}
	return nil
}

func (r *AirlineRepositoryImpl) FindByCode(ctx context.Context, db *gorm.DB, airline *entity.Airline, code string) error {
	err := db.WithContext(ctx).Where(column.Code.Eq(code)).Take(airline).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*AirlineRepositoryImpl).FindByCode")
	}
	return nil
}

func (r *AirlineRepositoryImpl) FindAll(ctx context.Context, db *gorm.DB, airlines *entity.AirlineList) error {
	err := db.WithContext(ctx).Order(column.CreatedAt.Str()).Find(airlines).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*AirlineRepositoryImpl).FindAll")
	}
	return nil
}
