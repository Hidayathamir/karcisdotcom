package entity

import (
	"time"

	"github.com/Hidayathamir/karcisdotcom/pkg/constant/table"
)

// The reason FlightScheduleFare is one row of the flight_schedules ⨝ fare_classes join is because
// used by search: a priced schedule in a single cabin/fare-basis.
type FlightScheduleFare struct {
	ID                 int64     `gorm:"column:id"`
	FareClassID        int64     `gorm:"column:fare_class_id"`
	AirlineCode        string    `gorm:"column:airline_code"`
	FlightNumber       string    `gorm:"column:flight_number"`
	OriginCode         string    `gorm:"column:origin_code"`
	DestinationCode    string    `gorm:"column:destination_code"`
	DepartureAt        time.Time `gorm:"column:departure_at"`
	ArrivalAt          time.Time `gorm:"column:arrival_at"`
	CabinClass         string    `gorm:"column:cabin_class"`
	FareBasisCode      string    `gorm:"column:fare_basis_code"`
	BasePriceCents     int64     `gorm:"column:base_price_cents"`
	TaxCents           int64     `gorm:"column:tax_cents"`
	FeeCents           int64     `gorm:"column:fee_cents"`
	BaggageAllowanceKg float64   `gorm:"column:baggage_allowance_kg"`
	Refundable         bool      `gorm:"column:refundable"`
	SeatsLeft          int       `gorm:"column:seats_left"`
}

func (fsf *FlightScheduleFare) TableName() string {
	return table.FlightSchedule
}

type FlightScheduleFareList []FlightScheduleFare
