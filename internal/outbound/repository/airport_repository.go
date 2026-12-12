package repository

import (
	"context"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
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
