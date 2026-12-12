package dto

import "time"

// The reason GetETicketResponse is the e-ticket issued for a PAID booking: the booking is because
// code (PNR), the flight snapshot taken at booking creation, and the stored
// passenger roster. QRPayload carries the booking reference as plain text so
// any QR encoder can render it; no QR image is generated server-side.
type GetETicketResponse struct {
	Code            string                     `json:"code"`
	Status          string                     `json:"status"`
	PaymentStatus   string                     `json:"payment_status"`
	AirlineCode     string                     `json:"airline_code"`
	FlightNumber    string                     `json:"flight_number"`
	OriginCode      string                     `json:"origin_code"`
	DestinationCode string                     `json:"destination_code"`
	DepartureAt     time.Time                  `json:"departure_at"`
	ArrivalAt       time.Time                  `json:"arrival_at"`
	CabinClass      string                     `json:"cabin_class"`
	FareBasisCode   string                     `json:"fare_basis_code"`
	PassengerCount  int                        `json:"passenger_count"`
	TotalPriceCents int64                      `json:"total_price_cents"`
	PaidAt          *time.Time                 `json:"paid_at,omitempty"`
	Passengers      []BookingPassengerResponse `json:"passengers"`
	QRPayload       string                     `json:"qr_payload"`
}
