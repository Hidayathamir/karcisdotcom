package entity

import (
	"time"

	"github.com/Hidayathamir/karcisdotcom/pkg/constant/table"
	"gorm.io/gorm"
)

// BookingStatus is the lifecycle state stored on a booking row. F5 creates
// PENDING_PAYMENT rows; a successful mock payment moves the booking to PAID,
// while a failed attempt leaves it PENDING_PAYMENT for retry.
type BookingStatus string

const (
	BookingStatusPendingPayment BookingStatus = "PENDING_PAYMENT"
	BookingStatusPaid           BookingStatus = "PAID"
)

// BookingPaymentStatus is the mock-gateway state, tracked separately from
// the booking lifecycle so a FAILED attempt stays distinguishable from a
// never-attempted (UNPAID) hold.
type BookingPaymentStatus string

const (
	BookingPaymentStatusUnpaid BookingPaymentStatus = "UNPAID"
	BookingPaymentStatusPaid   BookingPaymentStatus = "PAID"
	BookingPaymentStatusFailed BookingPaymentStatus = "FAILED"
)

type Booking struct {
	ID                     int64                `gorm:"column:id;primaryKey"`
	Code                   string               `gorm:"column:code"`
	UserID                 int64                `gorm:"column:user_id"`
	ScheduleID             int64                `gorm:"column:schedule_id"`
	FareClassID            *int64               `gorm:"column:fare_class_id"`
	AirlineCode            string               `gorm:"column:airline_code"`
	FlightNumber           string               `gorm:"column:flight_number"`
	OriginCode             string               `gorm:"column:origin_code"`
	DestinationCode        string               `gorm:"column:destination_code"`
	DepartureAt            time.Time            `gorm:"column:departure_at"`
	ArrivalAt              time.Time            `gorm:"column:arrival_at"`
	CabinClass             string               `gorm:"column:cabin_class"`
	FareBasisCode          string               `gorm:"column:fare_basis_code"`
	BasePriceCents         int64                `gorm:"column:base_price_cents"`
	TaxCents               int64                `gorm:"column:tax_cents"`
	FeeCents               int64                `gorm:"column:fee_cents"`
	TotalPerPassengerCents int64                `gorm:"column:total_per_passenger_cents"`
	TotalPriceCents        int64                `gorm:"column:total_price_cents"`
	PassengerCount         int                  `gorm:"column:passenger_count"`
	Status                 BookingStatus        `gorm:"column:status"`
	PaymentStatus          BookingPaymentStatus `gorm:"column:payment_status"`
	PaymentAmountCents     int64                `gorm:"column:payment_amount_cents"`
	PaidAt                 *time.Time           `gorm:"column:paid_at"`
	HoldExpiresAt          time.Time            `gorm:"column:hold_expires_at"`
	CreatedAt              time.Time            `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt              time.Time            `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt              gorm.DeletedAt       `gorm:"column:deleted_at"`
}

func (b *Booking) TableName() string {
	return table.Booking
}

type BookingList []Booking
