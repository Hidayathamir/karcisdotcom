package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryFlightFare.go -pkg=mock . FlightFareRepository

// The reason FlightFareRepository loads one priced schedule for the fare-detail API is because
// Split from FlightSearchRepository so the detail lookup stays in one place.
type FlightFareRepository interface {
	FindFare(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID int64, date time.Time, hasDate bool, cabinClass string) error
	FindFareByID(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID, fareClassID int64) error
}

var _ FlightFareRepository = &FlightFareRepositoryImpl{}

type FlightFareRepositoryImpl struct {
	Cfg *config.Config
}

func NewFlightFareRepository(cfg *config.Config) *FlightFareRepositoryImpl {
	return &FlightFareRepositoryImpl{
		Cfg: cfg,
	}
}
