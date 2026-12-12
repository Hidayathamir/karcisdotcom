package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryFlightSearch.go -pkg=mock . FlightSearchRepository

// The reason FlightSearchRepository prices schedules for one route/date/cabin in a is because
// single join. It is split from FlightScheduleRepository/FareClassRepository
// so this layer's generated search query stays in one place.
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
