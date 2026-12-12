package dto

import "time"

type MockPaymentRequest struct {
	UserID int64  `json:"-"      validate:"required,min=1"`
	Code   string `json:"-"      validate:"required"`
	Result string `json:"result" validate:"omitempty,oneof=SUCCESS FAILED"`
}

// MockPaymentResponse is the mock payment outcome for one booking. AmountCents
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
