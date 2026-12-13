package dependency_injection

import (
	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/cache"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/email"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/messaging"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/repository"
	"github.com/redis/go-redis/v9"
)

type Caches struct {
	UserCache cache.UserCache
}

func SetupCaches(redisClient *redis.Client) *Caches {
	var userCache cache.UserCache
	userCache = cache.NewUserCache(redisClient)
	userCache = cache.NewUserCacheMwLogger(userCache)

	return &Caches{
		UserCache: userCache,
	}
}

type Messagings struct {
	EmailProducer messaging.EmailProducer
}

func SetupMessagings(cfg *config.Config, repositories *Repositories) *Messagings {
	var emailProducer messaging.EmailProducer
	emailProducer = messaging.NewEmailProducer(cfg, repositories.OutboxRepository)
	emailProducer = messaging.NewEmailProducerMwLogger(emailProducer)

	return &Messagings{
		EmailProducer: emailProducer,
	}
}

type Repositories struct {
	UserRepository             repository.UserRepository
	OutboxRepository           repository.OutboxRepository
	IdempotencyRepository      repository.IdempotencyRepository
	AirportRepository          repository.AirportRepository
	AirlineRepository          repository.AirlineRepository
	FlightScheduleRepository   repository.FlightScheduleRepository
	FareClassRepository        repository.FareClassRepository
	FlightSearchRepository     repository.FlightSearchRepository
	FlightFareRepository       repository.FlightFareRepository
	BookingRepository          repository.BookingRepository
	BookingPassengerRepository repository.BookingPassengerRepository
}

func SetupRepositories(cfg *config.Config) *Repositories {
	var userRepository repository.UserRepository
	userRepository = repository.NewUserRepository(cfg)
	userRepository = repository.NewUserRepositoryMwLogger(userRepository)

	var outboxRepository repository.OutboxRepository
	outboxRepository = repository.NewOutboxRepository(cfg)
	outboxRepository = repository.NewOutboxRepositoryMwLogger(outboxRepository)

	var idempotencyRepository repository.IdempotencyRepository
	idempotencyRepository = repository.NewIdempotencyRepository(cfg)
	idempotencyRepository = repository.NewIdempotencyRepositoryMwLogger(idempotencyRepository)

	var airportRepository repository.AirportRepository
	airportRepository = repository.NewAirportRepository(cfg)
	airportRepository = repository.NewAirportRepositoryMwLogger(airportRepository)

	var airlineRepository repository.AirlineRepository
	airlineRepository = repository.NewAirlineRepository(cfg)
	airlineRepository = repository.NewAirlineRepositoryMwLogger(airlineRepository)

	var flightScheduleRepository repository.FlightScheduleRepository
	flightScheduleRepository = repository.NewFlightScheduleRepository(cfg)
	flightScheduleRepository = repository.NewFlightScheduleRepositoryMwLogger(flightScheduleRepository)

	var fareClassRepository repository.FareClassRepository
	fareClassRepository = repository.NewFareClassRepository(cfg)
	fareClassRepository = repository.NewFareClassRepositoryMwLogger(fareClassRepository)

	var flightSearchRepository repository.FlightSearchRepository
	flightSearchRepository = repository.NewFlightSearchRepository(cfg)
	flightSearchRepository = repository.NewFlightSearchRepositoryMwLogger(flightSearchRepository)

	var flightFareRepository repository.FlightFareRepository
	flightFareRepository = repository.NewFlightFareRepository(cfg)
	flightFareRepository = repository.NewFlightFareRepositoryMwLogger(flightFareRepository)

	var bookingRepository repository.BookingRepository
	bookingRepository = repository.NewBookingRepository(cfg)
	bookingRepository = repository.NewBookingRepositoryMwLogger(bookingRepository)

	var bookingPassengerRepository repository.BookingPassengerRepository
	bookingPassengerRepository = repository.NewBookingPassengerRepository(cfg)
	bookingPassengerRepository = repository.NewBookingPassengerRepositoryMwLogger(bookingPassengerRepository)

	return &Repositories{
		UserRepository:             userRepository,
		OutboxRepository:           outboxRepository,
		IdempotencyRepository:      idempotencyRepository,
		AirportRepository:          airportRepository,
		AirlineRepository:          airlineRepository,
		FlightScheduleRepository:   flightScheduleRepository,
		FareClassRepository:        fareClassRepository,
		FlightSearchRepository:     flightSearchRepository,
		FlightFareRepository:       flightFareRepository,
		BookingRepository:          bookingRepository,
		BookingPassengerRepository: bookingPassengerRepository,
	}
}

type Emails struct {
	UserEmailSender email.UserEmailSender
}

func SetupEmails(cfg *config.Config) *Emails {
	var userEmailSender email.UserEmailSender
	userEmailSender = email.NewUserEmailSender(cfg)
	userEmailSender = email.NewUserEmailSenderMwLogger(userEmailSender)

	return &Emails{
		UserEmailSender: userEmailSender,
	}
}
