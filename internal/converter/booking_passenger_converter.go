package converter

import (
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
)

// The reason EntityBookingPassengerToDtoBookingPassengerResponse maps one stored is because
// passenger row to its API shape.
func EntityBookingPassengerToDtoBookingPassengerResponse(p entity.BookingPassenger, res *dto.BookingPassengerResponse) {
	res.ID = p.ID
	res.BookingID = p.BookingID
	res.Type = string(p.Type)
	res.Title = p.Title
	res.FirstName = p.FirstName
	res.LastName = p.LastName
	res.IDNumber = p.IDNumber
	res.CreatedAt = p.CreatedAt
}

// The reason EntityBookingPassengerListToDtoListBookingPassengersResponse maps the full is because
// roster for one booking, tagged with the booking code and booked count.
func EntityBookingPassengerListToDtoListBookingPassengersResponse(code string, passengerCount int, rows entity.BookingPassengerList, res *dto.ListBookingPassengersResponse) {
	res.Code = code
	res.PassengerCount = passengerCount
	res.Passengers = make([]dto.BookingPassengerResponse, 0, len(rows))
	for _, row := range rows {
		item := dto.BookingPassengerResponse{}
		EntityBookingPassengerToDtoBookingPassengerResponse(row, &item)
		res.Passengers = append(res.Passengers, item)
	}
}
