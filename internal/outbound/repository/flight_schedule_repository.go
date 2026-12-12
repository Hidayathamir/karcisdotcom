package repository

import (
	"context"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockRepositoryFlightSchedule.go -pkg=mock . FlightScheduleRepository

type FlightScheduleRepository interface {
	Create(ctx context.Context, db *gorm.DB, schedule *entity.FlightSchedule) error
	FindByID(ctx context.Context, db *gorm.DB, schedule *entity.FlightSchedule, id int64) error
	FindByFlightNumberAndDeparture(ctx context.Context, db *gorm.DB, schedule *entity.FlightSchedule, flightNumber string, departureAt time.Time) error
	FindByRoute(ctx context.Context, db *gorm.DB, schedules *entity.FlightScheduleList, originCode, destinationCode string) error
	FindAll(ctx context.Context, db *gorm.DB, schedules *entity.FlightScheduleList) error
}

var _ FlightScheduleRepository = &FlightScheduleRepositoryImpl{}

type FlightScheduleRepositoryImpl struct {
	Cfg *config.Config
}

func NewFlightScheduleRepository(cfg *config.Config) *FlightScheduleRepositoryImpl {
	return &FlightScheduleRepositoryImpl{
		Cfg: cfg,
	}
}
