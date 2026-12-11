package http

import (
	"errors"
	"net/http"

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
	// The booking belongs to the authenticated user; a body user_id is never
	// trusted, so one user cannot book in another user's name.
	req.UserID = userAuth.ID

	res, err := c.Usecase.Create(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*BookingController).Create")
	}

	return response.Data(ctx, http.StatusOK, res)
}
