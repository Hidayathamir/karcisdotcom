package bookingusecase

import (
	"context"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseBooking.go -pkg=mock . BookingUsecase

type BookingUsecase interface {
	Create(ctx context.Context, req dto.CreateBookingRequest) (dto.CreateBookingResponse, error)
}

var _ BookingUsecase = &BookingUsecaseImpl{}

type BookingUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	BookingRepository    repository.BookingRepository
	FlightFareRepository repository.FlightFareRepository
}

func NewBookingUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	BookingRepository repository.BookingRepository,
	FlightFareRepository repository.FlightFareRepository,
) *BookingUsecaseImpl {
	return &BookingUsecaseImpl{
		Config:               Cfg,
		DB:                   DB,
		BookingRepository:    BookingRepository,
		FlightFareRepository: FlightFareRepository,
	}
}
