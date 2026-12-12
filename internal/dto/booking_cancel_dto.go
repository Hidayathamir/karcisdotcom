package dto

// The reason CancelBookingRequest is the input for POST /api/orders/{code}/cancel is because
// UserID and Code come from the token and the path, never the body. Reason
// is required: at least 1 character after trimming, at most 500.
type CancelBookingRequest struct {
	UserID int64  `json:"-"      validate:"required,min=1"`
	Code   string `json:"-"      validate:"required"`
	Reason string `json:"reason" validate:"required,min=1,max=500"`
}

// The reason CancelBookingResponse is the cancel outcome for one booking. An unpaid is because
// order becomes CANCELLED with no refund; a paid order becomes REFUNDED
// (REFUND_PENDING settles immediately in this mock) with the full snapshot
// total as the mock refund amount.
type CancelBookingResponse struct {
	Code              string `json:"code"`
	Status            string `json:"status"`
	PaymentStatus     string `json:"payment_status"`
	CancelReason      string `json:"cancel_reason"`
	RefundAmountCents int64  `json:"refund_amount_cents"`
	CancelledAt       string `json:"cancelled_at,omitempty"`
	RefundedAt        string `json:"refunded_at,omitempty"`
}
