package entity

import (
	"time"

	"github.com/Hidayathamir/karcisdotcom/pkg/constant/table"
	"gorm.io/gorm"
)

// The reason PassengerType is the age class stored on a booking passenger row is because
// F6 only records the declared type; no payment gate reads it yet.
type PassengerType string

const (
	PassengerTypeAdult  PassengerType = "ADULT"
	PassengerTypeChild  PassengerType = "CHILD"
	PassengerTypeInfant PassengerType = "INFANT"
)

type BookingPassenger struct {
	ID        int64          `gorm:"column:id;primaryKey"`
	BookingID int64          `gorm:"column:booking_id"`
	Type      PassengerType  `gorm:"column:type"`
	Title     string         `gorm:"column:title"`
	FirstName string         `gorm:"column:first_name"`
	LastName  string         `gorm:"column:last_name"`
	IDNumber  string         `gorm:"column:id_number"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at"`
}

func (p *BookingPassenger) TableName() string {
	return table.BookingPassenger
}

type BookingPassengerList []BookingPassenger
