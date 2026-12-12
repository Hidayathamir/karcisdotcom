package converter

import (
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
)

// The reason MockPayment charges the booking snapshot total through the simulated is because
// gateway. This is the sole allow site for mock payments; no real gateway.
func EntityBookingToDtoMockPaymentResponse(booking entity.Booking, res *dto.MockPaymentResponse) {
	res.Code = booking.Code
	res.Status = string(booking.Status)
	res.PaymentStatus = string(booking.PaymentStatus)
	res.AmountCents = booking.TotalPriceCents
	res.PaymentAmountCents = booking.PaymentAmountCents
	res.PassengerCount = booking.PassengerCount
	res.PaidAt = booking.PaidAt
	res.HoldExpiresAt = booking.HoldExpiresAt
}

// The reason EntityBookingToDtoCancelBookingResponse maps a cancelled booking to the is because
// cancel outcome. Timestamps render RFC3339; an empty time stays empty on
// the unpaid path (RefundedAt never set).
func EntityBookingToDtoCancelBookingResponse(booking entity.Booking, res *dto.CancelBookingResponse) {
	res.Code = booking.Code
	res.Status = string(booking.Status)
	res.PaymentStatus = string(booking.PaymentStatus)
	res.CancelReason = booking.CancelReason
	if booking.CancelledAt != nil {
		res.CancelledAt = booking.CancelledAt.Format(time.RFC3339)
	}
	res.RefundAmountCents = booking.RefundAmountCents
	if booking.RefundedAt != nil {
		res.RefundedAt = booking.RefundedAt.Format(time.RFC3339)
	}
}

// The reason EntityBookingToDtoCreateBookingResponse maps the persisted booking, is because
// including its fare snapshot, to the create response.
func EntityBookingToDtoCreateBookingResponse(booking entity.Booking, res *dto.CreateBookingResponse) {
	res.Code = booking.Code
	res.UserID = booking.UserID
	res.ScheduleID = booking.ScheduleID
	res.FareClassID = booking.FareClassID
	res.AirlineCode = booking.AirlineCode
	res.FlightNumber = booking.FlightNumber
	res.OriginCode = booking.OriginCode
	res.DestinationCode = booking.DestinationCode
	res.DepartureAt = booking.DepartureAt
	res.ArrivalAt = booking.ArrivalAt
	res.CabinClass = booking.CabinClass
	res.FareBasisCode = booking.FareBasisCode
	res.BasePriceCents = booking.BasePriceCents
	res.TaxCents = booking.TaxCents
	res.FeeCents = booking.FeeCents
	res.TotalPerPassengerCents = booking.TotalPerPassengerCents
	res.TotalPriceCents = booking.TotalPriceCents
	res.PassengerCount = booking.PassengerCount
	res.Status = string(booking.Status)
	res.HoldExpiresAt = booking.HoldExpiresAt
	res.CreatedAt = booking.CreatedAt
}
