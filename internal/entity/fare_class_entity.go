package entity

import (
	"time"

	"github.com/Hidayathamir/karcisdotcom/pkg/constant/table"
	"gorm.io/gorm"
)

type FareClass struct {
	ID                 int64          `gorm:"column:id;primaryKey"`
	ScheduleID         int64          `gorm:"column:schedule_id"`
	CabinClass         string         `gorm:"column:cabin_class"`
	FareBasisCode      string         `gorm:"column:fare_basis_code"`
	BasePriceCents     int64          `gorm:"column:base_price_cents"`
	TaxCents           int64          `gorm:"column:tax_cents"`
	FeeCents           int64          `gorm:"column:fee_cents"`
	BaggageAllowanceKg float64        `gorm:"column:baggage_allowance_kg"`
	Refundable         bool           `gorm:"column:refundable"`
	SeatsLeft          int            `gorm:"column:seats_left"`
	CreatedAt          time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt          time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt          gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (fc *FareClass) TableName() string {
	return table.FareClass
}

func (fc *FareClass) TotalPriceCents() int64 {
	return fc.BasePriceCents + fc.TaxCents + fc.FeeCents
}

type FareClassList []FareClass
