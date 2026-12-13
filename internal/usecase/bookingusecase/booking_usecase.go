package bookingusecase

import (
	"context"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseBooking.go -pkg=mock . BookingUsecase

type BookingUsecase interface {
	Create(ctx context.Context, req dto.CreateBookingRequest) (dto.CreateBookingResponse, error)
	AddPassengers(ctx context.Context, req dto.AddBookingPassengersRequest) (dto.AddBookingPassengersResponse, error)
	ListPassengers(ctx context.Context, userID int64, code string) (dto.ListBookingPassengersResponse, error)
	GetETicket(ctx context.Context, userID int64, code string) (dto.GetETicketResponse, error)
	MockPayment(ctx context.Context, req dto.MockPaymentRequest) (dto.MockPaymentResponse, error)
	ListOrders(ctx context.Context, req dto.ListOrdersRequest) (dto.ListOrdersResponse, error)
	GetOrder(ctx context.Context, userID int64, code string) (dto.GetOrderResponse, error)
	CancelBooking(ctx context.Context, req dto.CancelBookingRequest) (dto.CancelBookingResponse, error)
	// ExpireHolds expires up to limit due PENDING_PAYMENT holds and returns
	// their seats to the fare. It reports how many bookings expired; a lost
	// race against cancel/payment (or a sibling sweeper) returns no seats
	// for that booking and does not count it.
	ExpireHolds(ctx context.Context, now time.Time, limit int) (int64, error)
}

var _ BookingUsecase = &BookingUsecaseImpl{}

type BookingUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	BookingRepository          repository.BookingRepository
	FlightFareRepository       repository.FlightFareRepository
	BookingPassengerRepository repository.BookingPassengerRepository
	FareClassRepository        repository.FareClassRepository
}

func NewBookingUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	BookingRepository repository.BookingRepository,
	FlightFareRepository repository.FlightFareRepository,
	BookingPassengerRepository repository.BookingPassengerRepository,
	FareClassRepository repository.FareClassRepository,
) *BookingUsecaseImpl {
	return &BookingUsecaseImpl{
		Config:                     Cfg,
		DB:                         DB,
		BookingRepository:          BookingRepository,
		FlightFareRepository:       FlightFareRepository,
		BookingPassengerRepository: BookingPassengerRepository,
		FareClassRepository:        FareClassRepository,
	}
}
