package dependency_injection

import (
	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/inbound/http"
	"github.com/Hidayathamir/karcisdotcom/internal/inbound/http/middleware"
	"github.com/Hidayathamir/karcisdotcom/internal/inbound/messaging"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

type Controllers struct {
	UserController    *http.UserController
	FlightController  *http.FlightController
	BookingController *http.BookingController
}

func SetupControllers(cfg *config.Config, usecases *Usecases) *Controllers {
	userController := http.NewUserController(cfg, usecases.UserUsecase)
	flightController := http.NewFlightController(cfg, usecases.FlightUsecase)
	bookingController := http.NewBookingController(cfg, usecases.BookingUsecase)

	return &Controllers{
		UserController:    userController,
		FlightController:  flightController,
		BookingController: bookingController,
	}
}

type Consumers struct {
	EmailConsumer *messaging.EmailConsumer
}

func SetupConsumers(cfg *config.Config, usecases *Usecases) *Consumers {
	emailConsumer := messaging.NewEmailConsumer(usecases.UserUsecase)

	return &Consumers{
		EmailConsumer: emailConsumer,
	}
}

type Middlewares struct {
	AuthMiddleware           fiber.Handler
	CORSMiddleware           fiber.Handler
	TraceIDMiddleware        fiber.Handler
	OtelFiberMiddleware      fiber.Handler
	RecoverMiddleware        fiber.Handler
	RateLimitGuestMiddleware fiber.Handler
	LoginRateLimitMiddleware fiber.Handler
}

func SetupMiddlewares(cfg *config.Config, redisClient *redis.Client, usecases *Usecases) *Middlewares {
	authMiddleware := middleware.NewAuth(usecases.UserUsecase)
	corsMiddleware := middleware.NewCORS(cfg)
	traceIDMiddleware := middleware.NewTraceID()
	otelFiberMiddleware := middleware.NewOtelFiberMiddleware()
	recoverMiddleware := middleware.NewRecover()
	rateLimitGuestMiddleware := middleware.NewRateLimitGuest(cfg, redisClient)
	loginRateLimitMiddleware := middleware.NewRateLimitLogin(cfg, redisClient)

	return &Middlewares{
		AuthMiddleware:           authMiddleware,
		CORSMiddleware:           corsMiddleware,
		TraceIDMiddleware:        traceIDMiddleware,
		OtelFiberMiddleware:      otelFiberMiddleware,
		RecoverMiddleware:        recoverMiddleware,
		RateLimitGuestMiddleware: rateLimitGuestMiddleware,
		LoginRateLimitMiddleware: loginRateLimitMiddleware,
	}
}
