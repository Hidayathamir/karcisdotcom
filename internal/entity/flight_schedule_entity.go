package entity

import (
	"time"

	"github.com/Hidayathamir/karcisdotcom/pkg/constant/table"
	"gorm.io/gorm"
)

type FlightSchedule struct {
	ID              int64          `gorm:"column:id;primaryKey"`
	AirlineCode     string         `gorm:"column:airline_code"`
	FlightNumber    string         `gorm:"column:flight_number"`
	OriginCode      string         `gorm:"column:origin_code"`
	DestinationCode string         `gorm:"column:destination_code"`
	DepartureAt     time.Time      `gorm:"column:departure_at"`
	ArrivalAt       time.Time      `gorm:"column:arrival_at"`
	CreatedAt       time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt       time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt       gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (fs *FlightSchedule) TableName() string {
	return table.FlightSchedule
}

type FlightScheduleList []FlightSchedule
