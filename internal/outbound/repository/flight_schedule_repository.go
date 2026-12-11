package repository

import (
	"context"
	"net/http"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/constant/column"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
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

func (r *FlightScheduleRepositoryImpl) Create(ctx context.Context, db *gorm.DB, schedule *entity.FlightSchedule) error {
	err := db.WithContext(ctx).Create(schedule).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*FlightScheduleRepositoryImpl).Create")
	}
	return nil
}

func (r *FlightScheduleRepositoryImpl) FindByID(ctx context.Context, db *gorm.DB, schedule *entity.FlightSchedule, id int64) error {
	err := db.WithContext(ctx).Where(column.ID.Eq(id)).Take(schedule).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*FlightScheduleRepositoryImpl).FindByID")
	}
	return nil
}

func (r *FlightScheduleRepositoryImpl) FindByFlightNumberAndDeparture(ctx context.Context, db *gorm.DB, schedule *entity.FlightSchedule, flightNumber string, departureAt time.Time) error {
	fq, fv := column.FlightNumber.Eq(flightNumber)
	dq, dv := column.DepartureAt.Eq(departureAt)
	err := db.WithContext(ctx).Where(fq, fv).Where(dq, dv).Take(schedule).Error
	if err != nil {
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "repository.(*FlightScheduleRepositoryImpl).FindByFlightNumberAndDeparture")
	}
	return nil
}

func (r *FlightScheduleRepositoryImpl) FindByRoute(ctx context.Context, db *gorm.DB, schedules *entity.FlightScheduleList, originCode, destinationCode string) error {
	oq, ov := column.OriginCode.Eq(originCode)
	dq, dv := column.DestinationCode.Eq(destinationCode)
	err := db.WithContext(ctx).
		Where(oq, ov).
		Where(dq, dv).
		Order(column.DepartureAt.Str()).
		Find(schedules).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*FlightScheduleRepositoryImpl).FindByRoute")
	}
	return nil
}

func (r *FlightScheduleRepositoryImpl) FindAll(ctx context.Context, db *gorm.DB, schedules *entity.FlightScheduleList) error {
	err := db.WithContext(ctx).Order(column.DepartureAt.Str()).Find(schedules).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*FlightScheduleRepositoryImpl).FindAll")
	}
	return nil
}
