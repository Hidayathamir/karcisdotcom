package dependency_injection

import (
	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/usecase/bookingusecase"
	"github.com/Hidayathamir/karcisdotcom/internal/usecase/flightusecase"
	"github.com/Hidayathamir/karcisdotcom/internal/usecase/idempotencyusecase"
	"github.com/Hidayathamir/karcisdotcom/internal/usecase/userusecase"
	"gorm.io/gorm"
)

type Usecases struct {
	UserUsecase        userusecase.UserUsecase
	IdempotencyUsecase idempotencyusecase.IdempotencyUsecase
	FlightUsecase      flightusecase.FlightUsecase
	BookingUsecase     bookingusecase.BookingUsecase
}

func SetupUsecases(
	cfg *config.Config,
	db *gorm.DB,
	caches *Caches,
	messagings *Messagings,
	repositories *Repositories,
	emails *Emails,
) *Usecases {
	var idempotencyUsecase idempotencyusecase.IdempotencyUsecase
	idempotencyUsecase = idempotencyusecase.NewIdempotencyUsecase(cfg, db, repositories.IdempotencyRepository)
	idempotencyUsecase = idempotencyusecase.NewIdempotencyUsecaseMwLogger(idempotencyUsecase)

	var userUsecase userusecase.UserUsecase
	userUsecase = userusecase.NewUserUsecase(cfg, db, repositories.UserRepository, messagings.EmailProducer, emails.UserEmailSender, caches.UserCache)
	userUsecase = userusecase.NewUserUsecaseMwLogger(userUsecase)

	var flightUsecase flightusecase.FlightUsecase
	flightUsecase = flightusecase.NewFlightUsecase(cfg, db, repositories.FlightSearchRepository, repositories.FlightFareRepository)
	flightUsecase = flightusecase.NewFlightUsecaseMwLogger(flightUsecase)

	var bookingUsecase bookingusecase.BookingUsecase
	bookingUsecase = bookingusecase.NewBookingUsecase(cfg, db, repositories.BookingRepository, repositories.FlightFareRepository, repositories.BookingPassengerRepository, repositories.FareClassRepository)
	bookingUsecase = bookingusecase.NewBookingUsecaseMwLogger(bookingUsecase)

	return &Usecases{
		UserUsecase:        userUsecase,
		IdempotencyUsecase: idempotencyUsecase,
		FlightUsecase:      flightUsecase,
		BookingUsecase:     bookingUsecase,
	}
}
