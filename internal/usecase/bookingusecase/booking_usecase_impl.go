package bookingusecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/converter"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/validatorkit"
	"gorm.io/gorm"
)

const (
	defaultCabinClass     = "ECONOMY"
	defaultPassengerCount = 1
	holdDuration          = 15 * time.Minute
	bookingCodeLength     = 10
)

var errNotEnoughSeats = errors.New("not enough seats left for the passenger count")

// The reason Create books a priced schedule for the authenticated user. The fare is because
// lookup (404 when the schedule or fare does not exist) and the booking
// insert run in one transaction, so the fare snapshot either commits with
// the booking or not at all. The price is always snapshotted from the fare
// row, never from the request: a client cannot name its own total.
func (u *BookingUsecaseImpl) Create(ctx context.Context, req dto.CreateBookingRequest) (dto.CreateBookingResponse, error) {
	normalized := req
	normalized.CabinClass = strings.ToUpper(strings.TrimSpace(req.CabinClass))
	if err := validatorkit.Validate.Struct(&normalized); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.CreateBookingResponse{}, errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).Create")
	}
	req = normalized

	passengers := req.PassengerCount
	if passengers == 0 {
		passengers = defaultPassengerCount
	}
	cabinClass := req.CabinClass
	if cabinClass == "" {
		cabinClass = defaultCabinClass
	}

	now := time.Now().UTC()
	booking := entity.Booking{}

	// The reason The fare read and the insert share one transaction: check-then-insert is because
	// outside it would let a concurrent fare change slip between the two.
	err := u.DB.Transaction(func(tx *gorm.DB) error {
		row := entity.FlightScheduleFare{}
		var err error
		if req.FareClassID > 0 {
			err = u.FlightFareRepository.FindFareByID(ctx, tx, &row, req.ScheduleID, req.FareClassID)
		} else {
			err = u.FlightFareRepository.FindFare(ctx, tx, &row, req.ScheduleID, time.Time{}, false, cabinClass)
		}
		if err != nil {
			// The reason The repository already tags a missing fare as 404; anything else is because
			// stays 5xx so infra failures are not masked as not-found.
			return errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).Create")
		}
		if row.SeatsLeft < passengers {
			err := errkit.SetCode(errNotEnoughSeats, http.StatusConflict)
			return errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).Create")
		}

		code, err := generateBookingCode()
		if err != nil {
			return errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).Create")
		}

		fareClassID := row.FareClassID
		booking = entity.Booking{
			Code:                   code,
			UserID:                 req.UserID,
			ScheduleID:             row.ID,
			FareClassID:            &fareClassID,
			AirlineCode:            row.AirlineCode,
			FlightNumber:           row.FlightNumber,
			OriginCode:             row.OriginCode,
			DestinationCode:        row.DestinationCode,
			DepartureAt:            row.DepartureAt,
			ArrivalAt:              row.ArrivalAt,
			CabinClass:             row.CabinClass,
			FareBasisCode:          row.FareBasisCode,
			BasePriceCents:         row.BasePriceCents,
			TaxCents:               row.TaxCents,
			FeeCents:               row.FeeCents,
			TotalPerPassengerCents: row.BasePriceCents + row.TaxCents + row.FeeCents,
			PassengerCount:         passengers,
			Status:                 entity.BookingStatusPendingPayment,
			PaymentStatus:          entity.BookingPaymentStatusUnpaid,
			HoldExpiresAt:          now.Add(holdDuration),
		}
		booking.TotalPriceCents = booking.TotalPerPassengerCents * int64(passengers)

		if err := u.BookingRepository.Create(ctx, tx, &booking); err != nil {
			return errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).Create")
		}
		return nil
	})
	if err != nil {
		return dto.CreateBookingResponse{}, errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).Create")
	}

	res := dto.CreateBookingResponse{}
	converter.EntityBookingToDtoCreateBookingResponse(booking, &res)
	return res, nil
}

var (
	errPassengerOverCapacity  = errors.New("passenger count exceeds the booked passenger count")
	errBookingHoldExpired     = errors.New("booking hold has expired")
	errPassengerCountMismatch = errors.New("passenger count does not match the booking")
)

// The reason AddPassengers appends passengers to the owner's booking. The booking row is because
// is locked (SELECT ... FOR UPDATE) before the capacity check, so two
// concurrent appends serialize instead of both passing the count check and
// overrunning the booked count. Another user's code is a 404, a lapsed hold
// or an over-capacity append is a 409, and a partial append never commits.
// F7 additionally requires an exact roster match before payment.
func (u *BookingUsecaseImpl) AddPassengers(ctx context.Context, req dto.AddBookingPassengersRequest) (dto.AddBookingPassengersResponse, error) {
	normalized := req
	normalized.Code = strings.TrimSpace(req.Code)
	for i := range normalized.Passengers {
		normalized.Passengers[i].Type = strings.ToUpper(strings.TrimSpace(req.Passengers[i].Type))
		normalized.Passengers[i].Title = strings.ToUpper(strings.TrimSpace(req.Passengers[i].Title))
		normalized.Passengers[i].FirstName = strings.TrimSpace(req.Passengers[i].FirstName)
		normalized.Passengers[i].LastName = strings.TrimSpace(req.Passengers[i].LastName)
		normalized.Passengers[i].IDNumber = strings.TrimSpace(req.Passengers[i].IDNumber)
	}
	if err := validatorkit.Validate.Struct(&normalized); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.AddBookingPassengersResponse{}, errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).AddPassengers")
	}
	req = normalized

	booking := entity.Booking{}
	rows := entity.BookingPassengerList{}
	err := u.DB.Transaction(func(tx *gorm.DB) error {
		if err := u.BookingRepository.FindByCodeAndUserIDForUpdate(ctx, tx, &booking, req.Code, req.UserID); err != nil {
			return errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).AddPassengers")
		}
		if !time.Now().UTC().Before(booking.HoldExpiresAt) {
			err := errkit.SetCode(errBookingHoldExpired, http.StatusConflict)
			return errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).AddPassengers")
		}

		var count int64
		if err := u.BookingPassengerRepository.CountByBookingID(ctx, tx, &count, booking.ID); err != nil {
			return errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).AddPassengers")
		}
		if count+int64(len(req.Passengers)) > int64(booking.PassengerCount) {
			err := errkit.SetCode(errPassengerOverCapacity, http.StatusConflict)
			return errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).AddPassengers")
		}

		rows = make(entity.BookingPassengerList, 0, len(req.Passengers))
		for _, p := range req.Passengers {
			rows = append(rows, entity.BookingPassenger{
				BookingID: booking.ID,
				Type:      entity.PassengerType(p.Type),
				Title:     p.Title,
				FirstName: p.FirstName,
				LastName:  p.LastName,
				IDNumber:  p.IDNumber,
			})
		}
		if err := u.BookingPassengerRepository.CreateBatch(ctx, tx, &rows); err != nil {
			return errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).AddPassengers")
		}
		// The reason Re-read under the row lock so the response always carries the full is because
		// roster, including passengers appended by earlier calls.
		rows = entity.BookingPassengerList{}
		if err := u.BookingPassengerRepository.ListByBookingID(ctx, tx, &rows, booking.ID); err != nil {
			return errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).AddPassengers")
		}
		return nil
	})
	if err != nil {
		return dto.AddBookingPassengersResponse{}, errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).AddPassengers")
	}

	list := dto.ListBookingPassengersResponse{}
	converter.EntityBookingPassengerListToDtoListBookingPassengersResponse(booking.Code, booking.PassengerCount, rows, &list)
	return dto.AddBookingPassengersResponse(list), nil
}

// The reason ListPassengers returns the owner's roster for one booking. Another user's is because
// code is a 404, indistinguishable from a missing booking.
func (u *BookingUsecaseImpl) ListPassengers(ctx context.Context, userID int64, code string) (dto.ListBookingPassengersResponse, error) {
	if strings.TrimSpace(code) == "" || userID < 1 {
		err := errkit.SetCode(errors.New("invalid booking code or user"), http.StatusBadRequest)
		return dto.ListBookingPassengersResponse{}, errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).ListPassengers")
	}

	booking := entity.Booking{}
	if err := u.BookingRepository.FindByCodeAndUserID(ctx, u.DB, &booking, code, userID); err != nil {
		return dto.ListBookingPassengersResponse{}, errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).ListPassengers")
	}

	rows := entity.BookingPassengerList{}
	if err := u.BookingPassengerRepository.ListByBookingID(ctx, u.DB, &rows, booking.ID); err != nil {
		return dto.ListBookingPassengersResponse{}, errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).ListPassengers")
	}

	res := dto.ListBookingPassengersResponse{}
	converter.EntityBookingPassengerListToDtoListBookingPassengersResponse(booking.Code, booking.PassengerCount, rows, &res)
	return res, nil
}

var errTicketNotPaid = errors.New("e-ticket is available only after payment succeeds")

// The reason GetETicket returns the owner's e-ticket, issued only once the mock payment is because
// settled. The PAID gate checks both lifecycles, so a FAILED attempt, an
// unpaid hold, or a booking whose status drifted away from PAID never leaks a
// ticket or QR payload. Another user's code is a 404, indistinguishable from
// a missing booking. The read needs no transaction: nothing is mutated, and
// the booking+roster pair is a consistent snapshot enough for display.
func (u *BookingUsecaseImpl) GetETicket(ctx context.Context, userID int64, code string) (dto.GetETicketResponse, error) {
	if strings.TrimSpace(code) == "" || userID < 1 {
		err := errkit.SetCode(errors.New("invalid booking code or user"), http.StatusBadRequest)
		return dto.GetETicketResponse{}, errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).GetETicket")
	}

	booking := entity.Booking{}
	if err := u.BookingRepository.FindByCodeAndUserID(ctx, u.DB, &booking, code, userID); err != nil {
		return dto.GetETicketResponse{}, errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).GetETicket")
	}

	if booking.Status != entity.BookingStatusPaid || booking.PaymentStatus != entity.BookingPaymentStatusPaid {
		err := errkit.SetCode(errTicketNotPaid, http.StatusConflict)
		return dto.GetETicketResponse{}, errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).GetETicket")
	}

	rows := entity.BookingPassengerList{}
	if err := u.BookingPassengerRepository.ListByBookingID(ctx, u.DB, &rows, booking.ID); err != nil {
		return dto.GetETicketResponse{}, errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).GetETicket")
	}

	res := dto.GetETicketResponse{}
	converter.EntityBookingToDtoGetETicketResponse(booking, rows, &res)
	return res, nil
}

// The reason MockPayment settles the owner's booking through the simulated gateway is because
// The booking row is locked (SELECT ... FOR UPDATE) so concurrent attempts
// serialize: a PAID booking returns its stored outcome unchanged (idempotent,
// and a later "failed" call cannot un-pay it), while UNPAID/FAILED bookings
// require a live hold and an exact passenger roster — F6's payment gate.
// Success sets PAID on both lifecycles with the snapshot total; failure only
// records FAILED, leaving the booking PENDING_PAYMENT so retry stays possible
// until the hold lapses. Another user's code is a 404.
func (u *BookingUsecaseImpl) MockPayment(ctx context.Context, req dto.MockPaymentRequest) (dto.MockPaymentResponse, error) {
	normalized := req
	normalized.Code = strings.TrimSpace(req.Code)
	normalized.Result = strings.ToUpper(strings.TrimSpace(req.Result))
	if err := validatorkit.Validate.Struct(&normalized); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.MockPaymentResponse{}, errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).MockPayment")
	}
	req = normalized

	booking := entity.Booking{}
	now := time.Now().UTC()
	err := u.DB.Transaction(func(tx *gorm.DB) error {
		if err := u.BookingRepository.FindByCodeAndUserIDForUpdate(ctx, tx, &booking, req.Code, req.UserID); err != nil {
			return errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).MockPayment")
		}

		// The reason Already paid: replay the stored outcome under the row lock. This is because
		// check precedes the hold/roster gates so a repeat call (even "failed"
		// or after the hold lapsed) is a no-op success, never a charge or error.
		if booking.PaymentStatus == entity.BookingPaymentStatusPaid && booking.Status == entity.BookingStatusPaid {
			return nil
		}

		// The reason A cancelled or refunded booking can never be paid: its hold is void is because
		// and the e-ticket was invalidated by the cancel.
		if booking.Status != entity.BookingStatusPendingPayment || booking.PaymentStatus == entity.BookingPaymentStatusRefunded {
			err := errkit.SetCode(errBookingAlreadyCancelled, http.StatusConflict)
			return errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).MockPayment")
		}

		if !now.Before(booking.HoldExpiresAt) {
			err := errkit.SetCode(errBookingHoldExpired, http.StatusConflict)
			return errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).MockPayment")
		}

		var count int64
		if err := u.BookingPassengerRepository.CountByBookingID(ctx, tx, &count, booking.ID); err != nil {
			return errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).MockPayment")
		}
		if count != int64(booking.PassengerCount) {
			err := errkit.SetCode(errPassengerCountMismatch, http.StatusConflict)
			return errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).MockPayment")
		}

		if req.Result == "FAILED" {
			booking.PaymentStatus = entity.BookingPaymentStatusFailed
			booking.PaymentAmountCents = 0
			booking.PaidAt = nil
			if err := u.BookingRepository.Update(ctx, tx, &booking); err != nil {
				return errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).MockPayment")
			}
			return nil
		}

		booking.Status = entity.BookingStatusPaid
		booking.PaymentStatus = entity.BookingPaymentStatusPaid
		booking.PaymentAmountCents = booking.TotalPriceCents
		paidAt := now
		booking.PaidAt = &paidAt
		if err := u.BookingRepository.Update(ctx, tx, &booking); err != nil {
			return errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).MockPayment")
		}
		return nil
	})
	if err != nil {
		return dto.MockPaymentResponse{}, errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).MockPayment")
	}

	res := dto.MockPaymentResponse{}
	converter.EntityBookingToDtoMockPaymentResponse(booking, &res)
	return res, nil
}

// The reason generateBookingCode returns a short uppercase hex code. The unique index is because
// on bookings.code is the backstop: a collision fails the insert loudly
// instead of silently overwriting another booking.
func generateBookingCode() (string, error) {
	buf := make([]byte, bookingCodeLength/2)
	_, err := rand.Read(buf)
	if err != nil {
		return "", errkit.AddFuncName(err, "bookingusecase.generateBookingCode")
	}
	return strings.ToUpper(hex.EncodeToString(buf)), nil
}

const (
	defaultOrderPage = 1
	defaultOrderSize = 20
)

// The reason totalPages is the ceiling page count for a paged total; a zero total has is because
// zero pages.
func totalPages(total, size int64) int64 {
	if total == 0 || size == 0 {
		return 0
	}
	return (total + size - 1) / size
}

// The reason ListOrders returns one page of the caller's own orders, newest first. The is because
// query is always scoped to the token owner, so another user's orders can
// never appear; an unknown status filter is a 400, never an empty page.
func (u *BookingUsecaseImpl) ListOrders(ctx context.Context, req dto.ListOrdersRequest) (dto.ListOrdersResponse, error) {
	normalized := req
	normalized.Status = strings.ToUpper(strings.TrimSpace(req.Status))
	if err := validatorkit.Validate.Struct(&normalized); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ListOrdersResponse{}, errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).ListOrders")
	}
	req = normalized

	page := req.Page
	if page == 0 {
		page = defaultOrderPage
	}
	size := req.Size
	if size == 0 {
		size = defaultOrderSize
	}

	rows := entity.BookingList{}
	var total int64
	if err := u.BookingRepository.ListByUserID(ctx, u.DB, &rows, &total, req.UserID, req.Status, page, size); err != nil {
		return dto.ListOrdersResponse{}, errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).ListOrders")
	}

	res := dto.ListOrdersResponse{
		Orders:    make([]dto.OrderItem, 0, len(rows)),
		Status:    req.Status,
		Page:      page,
		Size:      size,
		TotalItem: total,
		TotalPage: totalPages(total, int64(size)),
	}
	for _, row := range rows {
		item := dto.OrderItem{}
		converter.EntityBookingToDtoOrderItem(row, &item)
		res.Orders = append(res.Orders, item)
	}
	return res, nil
}

// The reason GetOrder returns one owned order with its roster, payment state, and is because
// ticket status. Another user's code is a 404, indistinguishable from a
// missing order.
func (u *BookingUsecaseImpl) GetOrder(ctx context.Context, userID int64, code string) (dto.GetOrderResponse, error) {
	if strings.TrimSpace(code) == "" || userID < 1 {
		err := errkit.SetCode(errors.New("invalid booking code or user"), http.StatusBadRequest)
		return dto.GetOrderResponse{}, errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).GetOrder")
	}

	booking := entity.Booking{}
	if err := u.BookingRepository.FindByCodeAndUserID(ctx, u.DB, &booking, code, userID); err != nil {
		return dto.GetOrderResponse{}, errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).GetOrder")
	}

	rows := entity.BookingPassengerList{}
	if err := u.BookingPassengerRepository.ListByBookingID(ctx, u.DB, &rows, booking.ID); err != nil {
		return dto.GetOrderResponse{}, errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).GetOrder")
	}

	res := dto.GetOrderResponse{}
	converter.EntityBookingToDtoGetOrderResponse(booking, rows, &res)
	return res, nil
}

var errBookingAlreadyCancelled = errors.New("booking has already been cancelled")

// The reason CancelBooking cancels the owner's booking, with a mock refund when the is because
// booking was paid. The booking row is locked (SELECT ... FOR UPDATE) so a
// concurrent cancel/pay serializes: a second cancel returns 409 instead of
// double-refunding. An unpaid booking becomes CANCELLED; a PAID booking
// becomes REFUNDED with the full snapshot total as the mock refund amount
// (REFUND_PENDING is the transient lifecycle the mock settles immediately).
// Cancel invalidates the e-ticket/QR: GetETicket and MockPayment reject a
// cancelled booking. Another user's code is a 404.
func (u *BookingUsecaseImpl) CancelBooking(ctx context.Context, req dto.CancelBookingRequest) (dto.CancelBookingResponse, error) {
	normalized := req
	normalized.Code = strings.TrimSpace(req.Code)
	normalized.Reason = strings.TrimSpace(req.Reason)
	if err := validatorkit.Validate.Struct(&normalized); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.CancelBookingResponse{}, errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).CancelBooking")
	}
	req = normalized

	booking := entity.Booking{}
	now := time.Now().UTC()
	err := u.DB.Transaction(func(tx *gorm.DB) error {
		if err := u.BookingRepository.FindByCodeAndUserIDForUpdate(ctx, tx, &booking, req.Code, req.UserID); err != nil {
			return errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).CancelBooking")
		}

		switch {
		case booking.Status == entity.BookingStatusCancelled || booking.Status == entity.BookingStatusRefunded ||
			booking.Status == entity.BookingStatusRefundPending:
			err := errkit.SetCode(errBookingAlreadyCancelled, http.StatusConflict)
			return errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).CancelBooking")
		case booking.Status == entity.BookingStatusPaid && booking.PaymentStatus == entity.BookingPaymentStatusPaid:
			booking.Status = entity.BookingStatusRefunded
			booking.PaymentStatus = entity.BookingPaymentStatusRefunded
			booking.CancelReason = req.Reason
			booking.CancelledAt = &now
			booking.RefundAmountCents = booking.TotalPriceCents
			booking.RefundedAt = &now
		default:
			booking.Status = entity.BookingStatusCancelled
			booking.CancelReason = req.Reason
			booking.CancelledAt = &now
			booking.RefundAmountCents = 0
			booking.RefundedAt = nil
		}

		if err := u.BookingRepository.Update(ctx, tx, &booking); err != nil {
			return errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).CancelBooking")
		}
		return nil
	})
	if err != nil {
		return dto.CancelBookingResponse{}, errkit.AddFuncName(err, "bookingusecase.(*BookingUsecaseImpl).CancelBooking")
	}

	res := dto.CancelBookingResponse{}
	converter.EntityBookingToDtoCancelBookingResponse(booking, &res)
	return res, nil
}
