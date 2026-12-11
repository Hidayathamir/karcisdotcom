package http

import (
	"net/http"
	"strconv"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/inbound/http/response"
	"github.com/Hidayathamir/karcisdotcom/internal/usecase/flightusecase"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/logkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type FlightController struct {
	Cfg     *config.Config
	Usecase flightusecase.FlightUsecase
}

func NewFlightController(cfg *config.Config, usecase flightusecase.FlightUsecase) *FlightController {
	return &FlightController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

// Search godoc
//
//	@Summary		Search flights
//	@Description	Search priced flight schedules for a route, departure date (and optional return date), passenger count and cabin class. Supports one-way and round-trip search, sort by price, duration or departure time, and pagination. Unknown routes return an empty list.
//	@Tags			flights
//	@Produce		json
//	@Param			origin			query		string	true	"Origin airport code (IATA, e.g. CGK)"
//	@Param			destination		query		string	true	"Destination airport code (IATA, e.g. DPS)"
//	@Param			departure_date	query		string	true	"Departure date (YYYY-MM-DD)"
//	@Param			return_date		query		string	false	"Return date for round-trip (YYYY-MM-DD)"
//	@Param			passengers		query		int		false	"Passenger count (1-9, default 1)"
//	@Param			cabin_class		query		string	false	"Cabin class (ECONOMY, BUSINESS, ...; default ECONOMY)"
//	@Param			sort			query		string	false	"Sort by price, duration or departure (default departure)"
//	@Param			page			query		int		false	"Page number (default 1)"
//	@Param			size			query		int		false	"Page size (default 20, max 100)"
//	@Success		200				{object}	response.WebResponse[dto.FlightSearchResponse]
//	@Router			/api/flights/search [get]
func (c *FlightController) Search(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	req := dto.FlightSearchRequest{
		Origin:        ctx.Query("origin"),
		Destination:   ctx.Query("destination"),
		DepartureDate: ctx.Query("departure_date"),
		ReturnDate:    ctx.Query("return_date"),
		CabinClass:    ctx.Query("cabin_class"),
		Sort:          ctx.Query("sort"),
	}

	passengers, err := parseOptionalInt(ctx, "passengers")
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*FlightController).Search")
	}
	req.Passengers = passengers

	page, err := parseOptionalInt(ctx, "page")
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*FlightController).Search")
	}
	req.Page = page

	size, err := parseOptionalInt(ctx, "size")
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*FlightController).Search")
	}
	req.Size = size

	res, err := c.Usecase.SearchFlights(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*FlightController).Search")
	}

	paging := &response.PageMetadata{
		Page:      res.Page,
		Size:      res.Size,
		TotalItem: res.TotalItem,
		TotalPage: res.TotalPage,
	}
	return response.DataPaging(ctx, http.StatusOK, res, paging)
}

// GetFare godoc
//
//	@Summary		Get fare detail
//	@Description	Get the price breakdown for one flight schedule: base fare, taxes, fees and total per passenger, scaled by the passenger count. Also returns baggage allowance, refundable flag and mock seats left.
//	@Tags			flights
//	@Produce		json
//	@Param			schedule_id	path		int		true	"Flight schedule ID"
//	@Param			date		query		string	false	"Departure date (YYYY-MM-DD, alias departure_date)"
//	@Param			passengers	query		int		false	"Passenger count (1-9, default 1)"
//	@Param			cabin_class	query		string	false	"Cabin class (ECONOMY, BUSINESS, ...; default ECONOMY)"
//	@Success		200			{object}	response.WebResponse[dto.FlightFareResponse]
//	@Failure		400			{object}	response.WebResponse[any]
//	@Failure		404			{object}	response.WebResponse[any]
//	@Router			/api/flights/{schedule_id}/fare [get]
func (c *FlightController) GetFare(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	scheduleID, err := strconv.ParseInt(ctx.Params("schedule_id"), 10, 64)
	if err != nil || scheduleID < 1 {
		if err == nil {
			err = fiber.ErrBadRequest
		}
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*FlightController).GetFare")
	}

	req := dto.FlightFareRequest{
		ScheduleID:    scheduleID,
		Date:          ctx.Query("date"),
		DepartureDate: ctx.Query("departure_date"),
		CabinClass:    ctx.Query("cabin_class"),
	}

	passengers, err := parseOptionalInt(ctx, "passengers")
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*FlightController).GetFare")
	}
	req.Passengers = passengers

	res, err := c.Usecase.GetFare(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*FlightController).GetFare")
	}

	return response.Data(ctx, http.StatusOK, res)
}

func parseOptionalInt(ctx *fiber.Ctx, name string) (int, error) {
	raw := ctx.Query(name)
	if raw == "" {
		return 0, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return 0, errkit.AddFuncName(err, "http.parseOptionalInt")
	}
	return value, nil
}
