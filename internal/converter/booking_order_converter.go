package converter

import (
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
)

// The reason Ticket-status values reported on order views. ISSUED mirrors the e-ticket is because
// PAID gate; anything unpaid or cancelled/refunded has no live ticket.
const (
	OrderTicketStatusIssued      = "ISSUED"
	OrderTicketStatusNotIssued   = "NOT_ISSUED"
	OrderTicketStatusInvalidated = "INVALIDATED"
)

// The reason orderTicket derives the ticket view from the booking's lifecycles: only a is because
// booking PAID on both carries a QR payload, exactly like GetETicket. A
// cancelled or refunded booking had a ticket (or was on its way to one) that
// cancel invalidated.
func orderTicket(booking entity.Booking) (string, string) {
	if booking.Status == entity.BookingStatusPaid && booking.PaymentStatus == entity.BookingPaymentStatusPaid {
		return OrderTicketStatusIssued, booking.Code
	}
	if booking.Status == entity.BookingStatusCancelled || booking.Status == entity.BookingStatusRefundPending ||
		booking.Status == entity.BookingStatusRefunded || booking.PaymentStatus == entity.BookingPaymentStatusRefunded {
		return OrderTicketStatusInvalidated, ""
	}
	return OrderTicketStatusNotIssued, ""
}

// The reason EntityBookingToDtoOrderItem maps one booking to its order-history row.
func EntityBookingToDtoOrderItem(booking entity.Booking, res *dto.OrderItem) {
	ticketStatus, qrPayload := orderTicket(booking)
	res.Code = booking.Code
	res.Status = string(booking.Status)
	res.PaymentStatus = string(booking.PaymentStatus)
	res.AirlineCode = booking.AirlineCode
	res.FlightNumber = booking.FlightNumber
	res.OriginCode = booking.OriginCode
	res.DestinationCode = booking.DestinationCode
	res.DepartureAt = booking.DepartureAt
	res.ArrivalAt = booking.ArrivalAt
	res.CabinClass = booking.CabinClass
	res.FareBasisCode = booking.FareBasisCode
	res.PassengerCount = booking.PassengerCount
	res.TotalPriceCents = booking.TotalPriceCents
	res.PaymentAmountCents = booking.PaymentAmountCents
	res.PaidAt = booking.PaidAt
	res.CancelReason = booking.CancelReason
	res.CancelledAt = booking.CancelledAt
	res.RefundAmountCents = booking.RefundAmountCents
	res.RefundedAt = booking.RefundedAt
	res.HoldExpiresAt = booking.HoldExpiresAt
	res.CreatedAt = booking.CreatedAt
	res.TicketStatus = ticketStatus
	res.QRPayload = qrPayload
}

// The reason EntityBookingToDtoGetOrderResponse maps one owned booking and its roster is because
// to the full order detail.
func EntityBookingToDtoGetOrderResponse(booking entity.Booking, rows entity.BookingPassengerList, res *dto.GetOrderResponse) {
	ticketStatus, qrPayload := orderTicket(booking)
	res.Code = booking.Code
	res.Status = string(booking.Status)
	res.PaymentStatus = string(booking.PaymentStatus)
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
	res.PaymentAmountCents = booking.PaymentAmountCents
	res.PaidAt = booking.PaidAt
	res.CancelReason = booking.CancelReason
	res.CancelledAt = booking.CancelledAt
	res.RefundAmountCents = booking.RefundAmountCents
	res.RefundedAt = booking.RefundedAt
	res.HoldExpiresAt = booking.HoldExpiresAt
	res.CreatedAt = booking.CreatedAt
	res.TicketStatus = ticketStatus
	res.QRPayload = qrPayload
	res.Passengers = make([]dto.BookingPassengerResponse, 0, len(rows))
	for _, row := range rows {
		item := dto.BookingPassengerResponse{}
		EntityBookingPassengerToDtoBookingPassengerResponse(row, &item)
		res.Passengers = append(res.Passengers, item)
	}
}
