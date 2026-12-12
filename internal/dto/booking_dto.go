package dto

import "time"

// The reason CreateBookingRequest is the input for POST /api/bookings. UserID comes is because
// from the authenticated token, never the body. ScheduleID selects the
// flight; FareClassID optionally pins one fare basis, otherwise the
// cheapest fare in CabinClass is priced. PassengerCount defaults to 1.
type CreateBookingRequest struct {
	UserID         int64  `json:"user_id"         validate:"required,min=1"`
	ScheduleID     int64  `json:"schedule_id"     validate:"required,min=1"`
	FareClassID    int64  `json:"fare_class_id"   validate:"omitempty,min=1"`
	CabinClass     string `json:"cabin_class"     validate:"omitempty,oneof=ECONOMY BUSINESS FIRST PREMIUM_ECONOMY"`
	PassengerCount int    `json:"passenger_count" validate:"omitempty,min=1,max=9"`
}

// The reason CreateBookingResponse is the created booking: status and hold expiry are is because
// set server-side (PENDING_PAYMENT, 15 minutes), and the price fields are
// the fare snapshot taken at creation time.
type CreateBookingResponse struct {
	Code                   string    `json:"code"`
	UserID                 int64     `json:"user_id"`
	ScheduleID             int64     `json:"schedule_id"`
	FareClassID            *int64    `json:"fare_class_id,omitempty"`
	AirlineCode            string    `json:"airline_code"`
	FlightNumber           string    `json:"flight_number"`
	OriginCode             string    `json:"origin_code"`
	DestinationCode        string    `json:"destination_code"`
	DepartureAt            time.Time `json:"departure_at"`
	ArrivalAt              time.Time `json:"arrival_at"`
	CabinClass             string    `json:"cabin_class"`
	FareBasisCode          string    `json:"fare_basis_code"`
	BasePriceCents         int64     `json:"base_price_cents"`
	TaxCents               int64     `json:"tax_cents"`
	FeeCents               int64     `json:"fee_cents"`
	TotalPerPassengerCents int64     `json:"total_per_passenger_cents"`
	TotalPriceCents        int64     `json:"total_price_cents"`
	PassengerCount         int       `json:"passenger_count"`
	Status                 string    `json:"status"`
	HoldExpiresAt          time.Time `json:"hold_expires_at"`
	CreatedAt              time.Time `json:"created_at"`
}
