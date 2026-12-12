package column

type Column string

func (c Column) Str() string {
	return string(c)
}

func (c Column) Eq(value any) (string, any) {
	return string(c) + " = ?", value
}

func (c Column) In(value any) (string, any) {
	return string(c) + " IN ?", value
}

const (
	ID                 Column = "id"
	CreatedAt          Column = "created_at"
	Username           Column = "username"
	Status             Column = "status"
	VerificationToken  Column = "verification_token"
	Code               Column = "code"
	AirlineCode        Column = "airline_code"
	FlightNumber       Column = "flight_number"
	OriginCode         Column = "origin_code"
	DestinationCode    Column = "destination_code"
	DepartureAt        Column = "departure_at"
	ScheduleID         Column = "schedule_id"
	CabinClass         Column = "cabin_class"
	FareBasisCode      Column = "fare_basis_code"
	ArrivalAt          Column = "arrival_at"
	BasePriceCents     Column = "base_price_cents"
	TaxCents           Column = "tax_cents"
	FeeCents           Column = "fee_cents"
	SeatsLeft          Column = "seats_left"
	DeletedAt          Column = "deleted_at"
	BaggageAllowanceKg Column = "baggage_allowance_kg"
	Refundable         Column = "refundable"
	FareClassID        Column = "fare_class_id"
	UserID             Column = "user_id"
	HoldExpiresAt      Column = "hold_expires_at"
	TotalPriceCents    Column = "total_price_cents"
	PassengerCount     Column = "passenger_count"
	BookingID          Column = "booking_id"
	Type               Column = "type"
	Title              Column = "title"
	FirstName          Column = "first_name"
	LastName           Column = "last_name"
	IDNumber           Column = "id_number"
	PaymentStatus      Column = "payment_status"
	PaymentAmountCents Column = "payment_amount_cents"
	PaidAt             Column = "paid_at"
	CancelReason       Column = "cancel_reason"
	CancelledAt        Column = "cancelled_at"
	RefundAmountCents  Column = "refund_amount_cents"
	RefundedAt         Column = "refunded_at"
	Topic              Column = "topic"
	Key                Column = "key"
	UpdatedAt          Column = "updated_at"
	AttemptCount       Column = "attempt_count"
	NextAttemptAt      Column = "next_attempt_at"
	LastError          Column = "last_error"
	IdempotencyKey     Column = "idempotency_key"
	ConsumerGroup      Column = "consumer_group"
)
