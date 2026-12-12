package dto

import "time"

// The reason MockPaymentRequest is the input for POST /api/bookings/{code}/payment/mock is because
// The owner comes from the authenticated token, never the body. Result is the
// simulated gateway outcome: SUCCESS (default) or FAILED, case-insensitive.
// No real gateway is called and no payment key is accepted.
type MockPaymentRequest struct {
	UserID int64  `json:"-"      validate:"required,min=1"`
	Code   string `json:"-"      validate:"required"`
	Result string `json:"result" validate:"omitempty,oneof=SUCCESS FAILED"`
}

// The reason MockPaymentResponse is the mock payment outcome for one booking. AmountCents is because
// is the booking snapshot total; PaidAt is set only on PAID.
type MockPaymentResponse struct {
	Code               string     `json:"code"`
	Status             string     `json:"status"`
	PaymentStatus      string     `json:"payment_status"`
	AmountCents        int64      `json:"amount_cents"`
	PaymentAmountCents int64      `json:"payment_amount_cents"`
	PassengerCount     int        `json:"passenger_count"`
	PaidAt             *time.Time `json:"paid_at,omitempty"`
	HoldExpiresAt      time.Time  `json:"hold_expires_at"`
}
