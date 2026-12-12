package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryFlightFare.go -pkg=mock . FlightFareRepository

// FlightFareRepository loads one priced schedule for the fare-detail API.
// Split from FlightSearchRepository so the detail lookup stays in one place.
type FlightFareRepository interface {
	FindFare(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID int64, date time.Time, hasDate bool, cabinClass string) error
	FindFareByID(ctx context.Context, db *gorm.DB, fare *entity.FlightScheduleFare, scheduleID, fareClassID int64) error
}
