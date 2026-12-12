package http

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/inbound/http/response"
	"github.com/Hidayathamir/karcisdotcom/internal/usecase/bookingusecase"
	"github.com/Hidayathamir/karcisdotcom/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/logkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type BookingController struct {
	Cfg     *config.Config
	Usecase bookingusecase.BookingUsecase
}

func NewBookingController(cfg *config.Config, usecase bookingusecase.BookingUsecase) *BookingController {
	return &BookingController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

// Create godoc
//
//	@Summary		Create a booking with a price hold
//	@Description	Create a booking in PENDING_PAYMENT status with a generated booking code and a 15-minute mock hold expiry. The fare, flight and passenger count are snapped into one transaction; an unknown schedule or fare is a 404.
//	@Tags			bookings
//	@Produce		json
//	@Param			request	body	dto.CreateBookingRequest	true	"Create Booking Request"
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.CreateBookingResponse]
//	@Failure		400	{object}	response.WebResponse[any]
//	@Failure		404	{object}	response.WebResponse[any]
//	@Failure		409	{object}	response.WebResponse[any]
//	@Router			/api/bookings [post]
func (c *BookingController) Create(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())
	if userAuth == nil {
		err := errkit.SetCode(errors.New("unauthorized"), http.StatusUnauthorized)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*BookingController).Create")
	}

	req := dto.CreateBookingRequest{}
	err := ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*BookingController).Create")
	}
	// The reason The booking belongs to the authenticated user; a body user_id is never is because
	// trusted, so one user cannot book in another user's name.
	req.UserID = userAuth.ID

	res, err := c.Usecase.Create(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*BookingController).Create")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// AddPassengers godoc
//
//	@Summary		Add passengers to a booking
//	@Description	Append ADULT, CHILD or INFANT passengers to the caller's own booking. The whole append runs in one transaction; another user's code is a 404 and an append past the booked passenger count is a 409.
//	@Tags			bookings
//	@Produce		json
//	@Param			code	path	string							true	"Booking Code"
//	@Param			request	body	dto.AddBookingPassengersRequest	true	"Add Passengers Request"
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.AddBookingPassengersResponse]
//	@Failure		400	{object}	response.WebResponse[any]
//	@Failure		404	{object}	response.WebResponse[any]
//	@Failure		409	{object}	response.WebResponse[any]
//	@Router			/api/bookings/{code}/passengers [post]
func (c *BookingController) AddPassengers(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())
	if userAuth == nil {
		err := errkit.SetCode(errors.New("unauthorized"), http.StatusUnauthorized)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*BookingController).AddPassengers")
	}

	req := dto.AddBookingPassengersRequest{}
	err := ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*BookingController).AddPassengers")
	}
	// The reason owner and code come from the token and the path is because the body is client-controlled and must never name another user's booking
	req.UserID = userAuth.ID
	req.Code = ctx.Params("code")

	res, err := c.Usecase.AddPassengers(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*BookingController).AddPassengers")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// ListPassengers godoc
//
//	@Summary		List passengers of a booking
//	@Description	List the passengers stored on the caller's own booking in insertion order. Another user's code is a 404.
//	@Tags			bookings
//	@Produce		json
//	@Param			code	path	string	true	"Booking Code"
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.ListBookingPassengersResponse]
//	@Failure		400	{object}	response.WebResponse[any]
//	@Failure		404	{object}	response.WebResponse[any]
//	@Router			/api/bookings/{code}/passengers [get]
func (c *BookingController) ListPassengers(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())
	if userAuth == nil {
		err := errkit.SetCode(errors.New("unauthorized"), http.StatusUnauthorized)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*BookingController).ListPassengers")
	}

	res, err := c.Usecase.ListPassengers(ctx.UserContext(), userAuth.ID, ctx.Params("code"))
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*BookingController).ListPassengers")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// GetETicket godoc
//
//	@Summary		Get the e-ticket of a booking
//	@Description	Issue the e-ticket for the caller's own booking. Only a PAID booking has a ticket: an unpaid or failed booking is a 409, and another user's code is a 404. The QR payload is the booking code (PNR) as plain text for any QR encoder; no QR image is generated by the server.
//	@Tags			bookings
//	@Produce		json
//	@Param			code	path	string	true	"Booking Code"
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.GetETicketResponse]
//	@Failure		400	{object}	response.WebResponse[any]
//	@Failure		404	{object}	response.WebResponse[any]
//	@Failure		409	{object}	response.WebResponse[any]
//	@Router			/api/bookings/{code}/ticket [get]
func (c *BookingController) GetETicket(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())
	if userAuth == nil {
		err := errkit.SetCode(errors.New("unauthorized"), http.StatusUnauthorized)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*BookingController).GetETicket")
	}

	res, err := c.Usecase.GetETicket(ctx.UserContext(), userAuth.ID, ctx.Params("code"))
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*BookingController).GetETicket")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// MockPayment godoc
//
//	@Summary		Mock-pay a booking
//	@Description	Simulate payment for the caller's own booking. The result field (success default, or failed) is the mock gateway outcome; no real payment is processed. Success sets PAID, failure records FAILED and leaves the booking retryable until its hold expires. Passenger count must match the booking exactly. Repeat calls on a PAID booking are idempotent.
//	@Tags			bookings
//	@Produce		json
//	@Param			code	path	string					true	"Booking Code"
//	@Param			request	body	dto.MockPaymentRequest	true	"Mock Payment Request"
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.MockPaymentResponse]
//	@Failure		400	{object}	response.WebResponse[any]
//	@Failure		404	{object}	response.WebResponse[any]
//	@Failure		409	{object}	response.WebResponse[any]
//	@Router			/api/bookings/{code}/payment/mock [post]
func (c *BookingController) MockPayment(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())
	if userAuth == nil {
		err := errkit.SetCode(errors.New("unauthorized"), http.StatusUnauthorized)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*BookingController).MockPayment")
	}

	req := dto.MockPaymentRequest{}
	if len(ctx.Body()) > 0 {
		if err := ctx.BodyParser(&req); err != nil {
			err = errkit.SetCode(err, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return errkit.AddFuncName(err, "http.(*BookingController).MockPayment")
		}
	}
	// The reason owner and code come from the token and the path is because the body is client-controlled and must never name another user's booking
	req.UserID = userAuth.ID
	req.Code = ctx.Params("code")

	res, err := c.Usecase.MockPayment(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*BookingController).MockPayment")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// ListOrders godoc
//
//	@Summary		List the caller's orders
//	@Description	List the authenticated user's own orders, newest first, paginated. The status query (PENDING_PAYMENT or PAID) optionally filters by lifecycle; other users' orders never appear.
//	@Tags			bookings
//	@Produce		json
//	@Param			status	query	string	false	"Status Filter (PENDING_PAYMENT or PAID)"
//	@Param			page	query	int		false	"Page"
//	@Param			size	query	int		false	"Page Size"
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.ListOrdersResponse]
//	@Failure		400	{object}	response.WebResponse[any]
//	@Router			/api/orders [get]
func (c *BookingController) ListOrders(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())
	if userAuth == nil {
		err := errkit.SetCode(errors.New("unauthorized"), http.StatusUnauthorized)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*BookingController).ListOrders")
	}

	req := dto.ListOrdersRequest{
		UserID: userAuth.ID,
		Status: ctx.Query("status"),
	}
	// The reason Owner comes from the token, never the query; page/size parse here so a is because
	// non-numeric value is a 400 instead of a silent default.
	if raw := ctx.Query("page"); raw != "" {
		page, err := strconv.Atoi(raw)
		if err != nil {
			err = errkit.SetCode(err, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return errkit.AddFuncName(err, "http.(*BookingController).ListOrders")
		}
		req.Page = page
	}
	if raw := ctx.Query("size"); raw != "" {
		size, err := strconv.Atoi(raw)
		if err != nil {
			err = errkit.SetCode(err, http.StatusBadRequest)
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return errkit.AddFuncName(err, "http.(*BookingController).ListOrders")
		}
		req.Size = size
	}

	res, err := c.Usecase.ListOrders(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*BookingController).ListOrders")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// GetOrder godoc
//
//	@Summary		Get one order
//	@Description	Get the caller's own order by booking code, with its flight summary, passengers, payment state, and ticket status. Another user's code is a 404.
//	@Tags			bookings
//	@Produce		json
//	@Param			code	path	string	true	"Booking Code"
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.GetOrderResponse]
//	@Failure		400	{object}	response.WebResponse[any]
//	@Failure		404	{object}	response.WebResponse[any]
//	@Router			/api/orders/{code} [get]
func (c *BookingController) GetOrder(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())
	if userAuth == nil {
		err := errkit.SetCode(errors.New("unauthorized"), http.StatusUnauthorized)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*BookingController).GetOrder")
	}

	res, err := c.Usecase.GetOrder(ctx.UserContext(), userAuth.ID, ctx.Params("code"))
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*BookingController).GetOrder")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// CancelBooking godoc
//
//	@Summary		Cancel an order
//	@Description	Cancel the caller's own order with a reason. An unpaid order becomes CANCELLED; a paid order becomes REFUNDED with the full snapshot total as the mock refund amount. Cancel invalidates the e-ticket/QR. A second cancel is a 409, and another user's code is a 404.
//	@Tags			bookings
//	@Produce		json
//	@Param			code	path	string						true	"Booking Code"
//	@Param			request	body	dto.CancelBookingRequest	true	"Cancel Booking Request"
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.CancelBookingResponse]
//	@Failure		400	{object}	response.WebResponse[any]
//	@Failure		404	{object}	response.WebResponse[any]
//	@Failure		409	{object}	response.WebResponse[any]
//	@Router			/api/orders/{code}/cancel [post]
func (c *BookingController) CancelBooking(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())
	if userAuth == nil {
		err := errkit.SetCode(errors.New("unauthorized"), http.StatusUnauthorized)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*BookingController).CancelBooking")
	}

	req := dto.CancelBookingRequest{}
	if err := ctx.BodyParser(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*BookingController).CancelBooking")
	}
	// The reason owner and code come from the token and the path is because the body is client-controlled and must never name another user's booking
	req.UserID = userAuth.ID
	req.Code = ctx.Params("code")

	res, err := c.Usecase.CancelBooking(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*BookingController).CancelBooking")
	}

	return response.Data(ctx, http.StatusOK, res)
}
