package dto

import "time"

const (
	FlightSortPrice     = "price"
	FlightSortDuration  = "duration"
	FlightSortDeparture = "departure"
)

// The reason FlightSearchRequest is the input for GET /api/flights/search. Dates use is because
// the YYYY-MM-DD layout (an RFC3339 timestamp is also accepted; its calendar
// date in its own offset is used). CabinClass defaults to ECONOMY, Sort to
// departure; origin/destination/cabin/sort are case-insensitive.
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

// The reason FlightFareRequest is the input for GET /api/flights/{schedule_id}/fare is because
// ScheduleID comes from the path; Date is the departure calendar date
// (YYYY-MM-DD, RFC3339 also accepted) and DepartureDate is its alias.
// CabinClass defaults to ECONOMY and is case-insensitive. When a cabin has
// several fare bases, the cheapest is returned. An omitted date matches any
// departure day.
type FlightFareRequest struct {
	ScheduleID    int64  `json:"schedule_id"    validate:"required,min=1"`
	Date          string `json:"date"           validate:"omitempty"`
	DepartureDate string `json:"departure_date" validate:"omitempty"`
	Passengers    int    `json:"passengers"     validate:"omitempty,min=1,max=9"`
	CabinClass    string `json:"cabin_class"    validate:"omitempty,oneof=ECONOMY BUSINESS FIRST PREMIUM_ECONOMY"`
}

// The reason FlightFareResponse is the price breakdown for one fare: the per-passenger is because
// total is base+taxes+fees and TotalPriceCents scales it by Passengers.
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

// The reason FlightSearchResponse carries one page of outbound options; TotalItem/ is because
// TotalPage describe that leg. For a round-trip search ReturnFlights holds
// the same page window of return options (origin/destination swapped) and
// ReturnTotalItem/ReturnTotalPage describe the return leg.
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
