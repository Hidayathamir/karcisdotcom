package converter

import (
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
)

// The reason EntityFlightScheduleAndFareToDtoFlightFareResponse prices one schedule is because
// with one fare for the detail view: TotalPerPassengerCents is base+tax+fee
// and TotalPriceCents scales it by the passenger count.
func EntityFlightScheduleAndFareToDtoFlightFareResponse(schedule entity.FlightSchedule, fare entity.FareClass, passengers int, date string, res *dto.FlightFareResponse) {
	res.ScheduleID = schedule.ID
	res.AirlineCode = schedule.AirlineCode
	res.FlightNumber = schedule.FlightNumber
	res.OriginCode = schedule.OriginCode
	res.DestinationCode = schedule.DestinationCode
	res.DepartureAt = schedule.DepartureAt
	res.ArrivalAt = schedule.ArrivalAt
	res.DurationMinutes = int64(schedule.ArrivalAt.Sub(schedule.DepartureAt).Minutes())
	res.Date = date
	res.CabinClass = fare.CabinClass
	res.FareBasisCode = fare.FareBasisCode
	res.BasePriceCents = fare.BasePriceCents
	res.TaxCents = fare.TaxCents
	res.FeeCents = fare.FeeCents
	res.TotalPerPassengerCents = fare.TotalPriceCents()
	res.TotalPriceCents = fare.TotalPriceCents() * int64(passengers)
	res.Passengers = passengers
	res.SeatsLeft = fare.SeatsLeft
	res.BaggageAllowanceKg = fare.BaggageAllowanceKg
	res.Refundable = fare.Refundable
}

// The reason EntityFlightScheduleAndFareToDtoFlightSearchItem prices one schedule with is because
// one fare: PriceCents is the per-passenger total, TotalPriceCents scales it
// by the passenger count.
func EntityFlightScheduleAndFareToDtoFlightSearchItem(schedule entity.FlightSchedule, fare entity.FareClass, passengers int, res *dto.FlightSearchItem) {
	res.ScheduleID = schedule.ID
	res.AirlineCode = schedule.AirlineCode
	res.FlightNumber = schedule.FlightNumber
	res.OriginCode = schedule.OriginCode
	res.DestinationCode = schedule.DestinationCode
	res.DepartureAt = schedule.DepartureAt
	res.ArrivalAt = schedule.ArrivalAt
	res.DurationMinutes = int64(schedule.ArrivalAt.Sub(schedule.DepartureAt).Minutes())
	res.CabinClass = fare.CabinClass
	res.FareBasisCode = fare.FareBasisCode
	res.BasePriceCents = fare.BasePriceCents
	res.TaxCents = fare.TaxCents
	res.FeeCents = fare.FeeCents
	res.PriceCents = fare.TotalPriceCents()
	res.TotalPriceCents = fare.TotalPriceCents() * int64(passengers)
	res.SeatsLeft = fare.SeatsLeft
	res.BaggageAllowanceKg = fare.BaggageAllowanceKg
	res.Refundable = fare.Refundable
}
