package dto

import "time"

// The reason ListOrdersRequest is the input for GET /api/orders. UserID comes from the is because
// authenticated token, never the query. Status optionally filters by booking
// lifecycle (PENDING_PAYMENT or PAID, case-insensitive); Page/Size follow the
// flight-search pagination defaults.
type ListOrdersRequest struct {
	UserID int64  `json:"user_id" validate:"required,min=1"`
	Status string `json:"status"  validate:"omitempty,oneof=PENDING_PAYMENT PAID CANCELLED REFUND_PENDING REFUNDED"`
	Page   int    `json:"page"    validate:"omitempty,min=1"`
	Size   int    `json:"size"    validate:"omitempty,min=1,max=100"`
}

// The reason OrderItem is one row of the caller's order history: the booking header is because
// with its flight summary and price snapshot, without the roster. A PAID
// order carries its ticket (TicketStatus ISSUED, QRPayload = booking code);
// an unpaid one has no ticket yet.
type OrderItem struct {
	Code               string     `json:"code"`
	Status             string     `json:"status"`
	PaymentStatus      string     `json:"payment_status"`
	AirlineCode        string     `json:"airline_code"`
	FlightNumber       string     `json:"flight_number"`
	OriginCode         string     `json:"origin_code"`
	DestinationCode    string     `json:"destination_code"`
	DepartureAt        time.Time  `json:"departure_at"`
	ArrivalAt          time.Time  `json:"arrival_at"`
	CabinClass         string     `json:"cabin_class"`
	FareBasisCode      string     `json:"fare_basis_code"`
	PassengerCount     int        `json:"passenger_count"`
	TotalPriceCents    int64      `json:"total_price_cents"`
	PaymentAmountCents int64      `json:"payment_amount_cents"`
	PaidAt             *time.Time `json:"paid_at,omitempty"`
	CancelReason       string     `json:"cancel_reason,omitempty"`
	CancelledAt        *time.Time `json:"cancelled_at,omitempty"`
	RefundAmountCents  int64      `json:"refund_amount_cents"`
	RefundedAt         *time.Time `json:"refunded_at,omitempty"`
	HoldExpiresAt      time.Time  `json:"hold_expires_at"`
	CreatedAt          time.Time  `json:"created_at"`
	TicketStatus       string     `json:"ticket_status"`
	QRPayload          string     `json:"qr_payload,omitempty"`
}

// The reason ListOrdersResponse is one page of the caller's orders, newest first, is because
// with the unpaged totals for the same filter.
type ListOrdersResponse struct {
	Orders    []OrderItem `json:"orders"`
	Status    string      `json:"status,omitempty"`
	Page      int         `json:"page"`
	Size      int         `json:"size"`
	TotalItem int64       `json:"total_item"`
	TotalPage int64       `json:"total_page"`
}

// The reason GetOrderResponse is one owned order in full: flight snapshot, passenger is because
// roster, payment state, and ticket status (ISSUED with its QR payload only
// once PAID, mirroring the e-ticket gate).
type GetOrderResponse struct {
	Code                   string                     `json:"code"`
	Status                 string                     `json:"status"`
	PaymentStatus          string                     `json:"payment_status"`
	AirlineCode            string                     `json:"airline_code"`
	FlightNumber           string                     `json:"flight_number"`
	OriginCode             string                     `json:"origin_code"`
	DestinationCode        string                     `json:"destination_code"`
	DepartureAt            time.Time                  `json:"departure_at"`
	ArrivalAt              time.Time                  `json:"arrival_at"`
	CabinClass             string                     `json:"cabin_class"`
	FareBasisCode          string                     `json:"fare_basis_code"`
	BasePriceCents         int64                      `json:"base_price_cents"`
	TaxCents               int64                      `json:"tax_cents"`
	FeeCents               int64                      `json:"fee_cents"`
	TotalPerPassengerCents int64                      `json:"total_per_passenger_cents"`
	TotalPriceCents        int64                      `json:"total_price_cents"`
	PassengerCount         int                        `json:"passenger_count"`
	PaymentAmountCents     int64                      `json:"payment_amount_cents"`
	PaidAt                 *time.Time                 `json:"paid_at,omitempty"`
	CancelReason           string                     `json:"cancel_reason,omitempty"`
	CancelledAt            *time.Time                 `json:"cancelled_at,omitempty"`
	RefundAmountCents      int64                      `json:"refund_amount_cents"`
	RefundedAt             *time.Time                 `json:"refunded_at,omitempty"`
	HoldExpiresAt          time.Time                  `json:"hold_expires_at"`
	CreatedAt              time.Time                  `json:"created_at"`
	TicketStatus           string                     `json:"ticket_status"`
	QRPayload              string                     `json:"qr_payload,omitempty"`
	Passengers             []BookingPassengerResponse `json:"passengers"`
}
