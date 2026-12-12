package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryFlightSearch.go -pkg=mock . FlightSearchRepository

type FlightSearchRepository interface {
	Search(ctx context.Context, db *gorm.DB, rows *entity.FlightScheduleFareList, count *int64, originCode, destinationCode string, date time.Time, cabinClass, sort string, passengers, page, size int) error
}

var _ FlightSearchRepository = &FlightSearchRepositoryImpl{}

type FlightSearchRepositoryImpl struct {
	Cfg *config.Config
}

func NewFlightSearchRepository(cfg *config.Config) *FlightSearchRepositoryImpl {
	return &FlightSearchRepositoryImpl{
		Cfg: cfg,
	}
}
