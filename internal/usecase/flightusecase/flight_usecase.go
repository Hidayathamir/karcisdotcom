package flightusecase

import (
	"context"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/repository"
	"gorm.io/gorm"
)

//go:generate moq -out=../../mock/MockUsecaseFlight.go -pkg=mock . FlightUsecase

type FlightUsecase interface {
	SearchFlights(ctx context.Context, req dto.FlightSearchRequest) (dto.FlightSearchResponse, error)
	GetFare(ctx context.Context, req dto.FlightFareRequest) (dto.FlightFareResponse, error)
}

var _ FlightUsecase = &FlightUsecaseImpl{}

type FlightUsecaseImpl struct {
	Config *config.Config
	DB     *gorm.DB

	FlightSearchRepository repository.FlightSearchRepository
	FlightFareRepository   repository.FlightFareRepository
}

func NewFlightUsecase(
	Cfg *config.Config,
	DB *gorm.DB,
	FlightSearchRepository repository.FlightSearchRepository,
	FlightFareRepository repository.FlightFareRepository,
) *FlightUsecaseImpl {
	return &FlightUsecaseImpl{
		Config:                 Cfg,
		DB:                     DB,
		FlightSearchRepository: FlightSearchRepository,
		FlightFareRepository:   FlightFareRepository,
	}
}
