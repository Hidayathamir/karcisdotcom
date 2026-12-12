package route

import (
	_ "github.com/Hidayathamir/karcisdotcom/api" // The reason need import for swagger
	"github.com/Hidayathamir/karcisdotcom/internal/dependency_injection"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
)

func Setup(app *fiber.App, controllers *dependency_injection.Controllers, middlewares *dependency_injection.Middlewares) {
	root := app.Group("")

	root.Use(middlewares.RecoverMiddleware)

	setupHomeRoute(root)
	setupSwaggerRoute(root)

	api := root.Group("/api", middlewares.OtelFiberMiddleware, middlewares.TraceIDMiddleware)

	setupGuestRoute(api, controllers, middlewares)

	// The reason Fare detail is public: register it on the guest chain, outside the is because
	// AuthMiddleware group below (Fiber applies group middleware to every
	// route registered on the group, so an authenticated registration would
	// 401 unauthenticated fare lookups).
	setupFlightRoute(api, controllers)

	authenticated := api.Group("", middlewares.AuthMiddleware)
	setupAuthRoute(authenticated, controllers)
}

func setupHomeRoute(router fiber.Router) {
	router.Get("/", func(ctx *fiber.Ctx) error {
		return ctx.SendString("hi")
	})
}

func setupSwaggerRoute(router fiber.Router) {
	router.Get("/swagger/*", swagger.HandlerDefault)
}

func setupGuestRoute(router fiber.Router, controllers *dependency_injection.Controllers, middlewares *dependency_injection.Middlewares) {
	users := router.Group("/users")
	{
		users.Post("", middlewares.RateLimitGuestMiddleware, controllers.UserController.Register)
		users.Post("/_login", middlewares.RateLimitGuestMiddleware, middlewares.LoginRateLimitMiddleware, controllers.UserController.Login)
		users.Get("/_verify_email", middlewares.RateLimitGuestMiddleware, controllers.UserController.VerifyEmail)
	}

	flights := router.Group("/flights")
	{
		flights.Get("/search", controllers.FlightController.Search)
	}
}

func setupFlightRoute(router fiber.Router, controllers *dependency_injection.Controllers) {
	flights := router.Group("/flights")
	{
		flights.Get("/:schedule_id/fare", controllers.FlightController.GetFare)
	}
}

func setupAuthRoute(router fiber.Router, controllers *dependency_injection.Controllers) {
	users := router.Group("/users")
	{
		users.Patch("/_current", controllers.UserController.Update)
		users.Get("/_current", controllers.UserController.Current)
		users.Get("/:id", controllers.UserController.GetProfile)
	}

	bookings := router.Group("/bookings")
	{
		bookings.Post("", controllers.BookingController.Create)
		bookings.Post("/:code/passengers", controllers.BookingController.AddPassengers)
		bookings.Get("/:code/passengers", controllers.BookingController.ListPassengers)
		bookings.Post("/:code/payment/mock", controllers.BookingController.MockPayment)
		bookings.Get("/:code/ticket", controllers.BookingController.GetETicket)
	}

	orders := router.Group("/orders")
	{
		orders.Get("", controllers.BookingController.ListOrders)
		orders.Get("/:code", controllers.BookingController.GetOrder)
		orders.Post("/:code/cancel", controllers.BookingController.CancelBooking)
	}
}
