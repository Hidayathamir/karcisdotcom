package entity

import (
	"time"

	"github.com/Hidayathamir/karcisdotcom/pkg/constant/table"
	"gorm.io/gorm"
)

type Airport struct {
	ID        int64          `gorm:"column:id;primaryKey"`
	Code      string         `gorm:"column:code"`
	Name      string         `gorm:"column:name"`
	City      string         `gorm:"column:city"`
	Country   string         `gorm:"column:country"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (a *Airport) TableName() string {
	return table.Airport
}

type AirportList []Airport
