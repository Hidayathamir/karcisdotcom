package dto

import "time"

const (
	FlightSortPrice     = "price"
	FlightSortDuration  = "duration"
	FlightSortDeparture = "departure"
)

type FlightSearchRequest struct {
	Origin        string `json:"origin"         validate:"required,len=3"`
	Destination   string `json:"destination"    validate:"required,len=3"`
	DepartureDate string `json:"departure_date" validate:"required"`
	ReturnDate    string `json:"return_date"    validate:"omitempty"`
	Passengers    int    `json:"passengers"     validate:"omitempty,min=1,max=9"`
	CabinClass    string `json:"cabin_class"    validate:"omitempty,oneof=ECONOMY BUSINESS FIRST PREMIUM_ECONOMY"`
	Sort          string `json:"sort"           validate:"omitempty,oneof=price duration departure"`
	Page          int    `json:"page"           validate:"omitempty,min=1"`
	Size          int    `json:"size"           validate:"omitempty,min=1,max=100"`
}

type FlightSearchItem struct {
	ScheduleID         int64     `json:"schedule_id"`
	AirlineCode        string    `json:"airline_code"`
	FlightNumber       string    `json:"flight_number"`
	OriginCode         string    `json:"origin_code"`
	DestinationCode    string    `json:"destination_code"`
	DepartureAt        time.Time `json:"departure_at"`
	ArrivalAt          time.Time `json:"arrival_at"`
	DurationMinutes    int64     `json:"duration_minutes"`
	CabinClass         string    `json:"cabin_class"`
	FareBasisCode      string    `json:"fare_basis_code"`
	BasePriceCents     int64     `json:"base_price_cents"`
	TaxCents           int64     `json:"tax_cents"`
	FeeCents           int64     `json:"fee_cents"`
	PriceCents         int64     `json:"price_cents"`
	TotalPriceCents    int64     `json:"total_price_cents"`
	SeatsLeft          int       `json:"seats_left"`
	BaggageAllowanceKg float64   `json:"baggage_allowance_kg"`
	Refundable         bool      `json:"refundable"`
}

type FlightFareRequest struct {
	ScheduleID    int64  `json:"schedule_id"    validate:"required,min=1"`
	Date          string `json:"date"           validate:"omitempty"`
	DepartureDate string `json:"departure_date" validate:"omitempty"`
	Passengers    int    `json:"passengers"     validate:"omitempty,min=1,max=9"`
	CabinClass    string `json:"cabin_class"    validate:"omitempty,oneof=ECONOMY BUSINESS FIRST PREMIUM_ECONOMY"`
}

type FlightFareResponse struct {
	ScheduleID             int64     `json:"schedule_id"`
	AirlineCode            string    `json:"airline_code"`
	FlightNumber           string    `json:"flight_number"`
	OriginCode             string    `json:"origin_code"`
	DestinationCode        string    `json:"destination_code"`
	DepartureAt            time.Time `json:"departure_at"`
	ArrivalAt              time.Time `json:"arrival_at"`
	DurationMinutes        int64     `json:"duration_minutes"`
	Date                   string    `json:"date"`
	CabinClass             string    `json:"cabin_class"`
	FareBasisCode          string    `json:"fare_basis_code"`
	BasePriceCents         int64     `json:"base_price_cents"`
	TaxCents               int64     `json:"tax_cents"`
	FeeCents               int64     `json:"fee_cents"`
	TotalPerPassengerCents int64     `json:"total_per_passenger_cents"`
	TotalPriceCents        int64     `json:"total_price_cents"`
	Passengers             int       `json:"passengers"`
	BaggageAllowanceKg     float64   `json:"baggage_allowance_kg"`
	Refundable             bool      `json:"refundable"`
	SeatsLeft              int       `json:"seats_left"`
}

type FlightSearchResponse struct {
	Origin          string             `json:"origin"`
	Destination     string             `json:"destination"`
	DepartureDate   string             `json:"departure_date"`
	ReturnDate      string             `json:"return_date,omitempty"`
	Passengers      int                `json:"passengers"`
	CabinClass      string             `json:"cabin_class"`
	Sort            string             `json:"sort"`
	Flights         []FlightSearchItem `json:"flights"`
	ReturnFlights   []FlightSearchItem `json:"return_flights,omitempty"`
	Page            int                `json:"page"`
	Size            int                `json:"size"`
	TotalItem       int64              `json:"total_item"`
	TotalPage       int64              `json:"total_page"`
	ReturnTotalItem *int64             `json:"return_total_item"`
	ReturnTotalPage *int64             `json:"return_total_page"`
}
