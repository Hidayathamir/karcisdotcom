package dto

import "time"

// The reason AddBookingPassengersRequest is the input for is because
// POST /api/bookings/{code}/passengers. The booking is addressed by its
// public code; the owner comes from the authenticated token, never the body.
type AddBookingPassengersRequest struct {
	UserID     int64                     `json:"-"          validate:"required,min=1"`
	Code       string                    `json:"-"          validate:"required"`
	Passengers []BookingPassengerRequest `json:"passengers" validate:"required,min=1,dive"`
}

type BookingPassengerRequest struct {
	Type      string `json:"type"       validate:"required,oneof=ADULT CHILD INFANT"`
	Title     string `json:"title"      validate:"required,oneof=MR MRS MS MISS DR"`
	FirstName string `json:"first_name" validate:"required"`
	LastName  string `json:"last_name"  validate:"required"`
	IDNumber  string `json:"id_number"  validate:"omitempty"`
}

// The reason BookingPassengerResponse is one stored passenger row.
type BookingPassengerResponse struct {
	ID        int64     `json:"id"`
	BookingID int64     `json:"booking_id"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	IDNumber  string    `json:"id_number,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// The reason AddBookingPassengersResponse echoes the booking and every passenger now is because
// stored on it, so the client sees the full roster after the append.
type AddBookingPassengersResponse struct {
	Code           string                     `json:"code"`
	PassengerCount int                        `json:"passenger_count"`
	Passengers     []BookingPassengerResponse `json:"passengers"`
}

// The reason ListBookingPassengersResponse is the roster for one booking.
type ListBookingPassengersResponse struct {
	Code           string                     `json:"code"`
	PassengerCount int                        `json:"passenger_count"`
	Passengers     []BookingPassengerResponse `json:"passengers"`
}
