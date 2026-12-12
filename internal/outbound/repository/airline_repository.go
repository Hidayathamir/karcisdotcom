package repository

import (
	"context"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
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
