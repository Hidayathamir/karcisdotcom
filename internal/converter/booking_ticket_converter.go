package converter

import (
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
)

// The reason EntityBookingToDtoGetETicketResponse maps a paid booking and its roster to is because
// the e-ticket shape. QRPayload is the booking code itself, so it encodes
// exactly the booking reference and nothing else.
func EntityBookingToDtoGetETicketResponse(booking entity.Booking, rows entity.BookingPassengerList, res *dto.GetETicketResponse) {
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
	res.PaidAt = booking.PaidAt
	res.QRPayload = booking.Code
	res.Passengers = make([]dto.BookingPassengerResponse, 0, len(rows))
	for _, row := range rows {
		item := dto.BookingPassengerResponse{}
		EntityBookingPassengerToDtoBookingPassengerResponse(row, &item)
		res.Passengers = append(res.Passengers, item)
	}
}
