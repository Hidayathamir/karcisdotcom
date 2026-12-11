package flightusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/mock"
	"github.com/Hidayathamir/karcisdotcom/internal/usecase/flightusecase"
	"github.com/Hidayathamir/karcisdotcom/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestNewFlightUsecaseMwLogger(t *testing.T) {
	u := flightusecase.NewFlightUsecaseMwLogger(&mock.FlightUsecaseMock{})
	require.NotEmpty(t, u)
}

func TestFlightUsecaseMwLogger_SearchFlights(t *testing.T) {
	logkit.SetLogger(logrus.New())

	next := &mock.FlightUsecaseMock{}
	u := &flightusecase.FlightUsecaseMwLogger{Next: next}
	next.SearchFlightsFunc = func(ctx context.Context, req dto.FlightSearchRequest) (dto.FlightSearchResponse, error) {
		return dto.FlightSearchResponse{Origin: req.Origin}, nil
	}

	res, err := u.SearchFlights(context.Background(), dto.FlightSearchRequest{Origin: "CGK"})
	require.NoError(t, err)
	require.Equal(t, "CGK", res.Origin)
}

func TestFlightUsecaseMwLogger_GetFare(t *testing.T) {
	logkit.SetLogger(logrus.New())
	next := &mock.FlightUsecaseMock{}
	u := &flightusecase.FlightUsecaseMwLogger{Next: next}
	next.GetFareFunc = func(ctx context.Context, req dto.FlightFareRequest) (dto.FlightFareResponse, error) {
		return dto.FlightFareResponse{ScheduleID: req.ScheduleID}, nil
	}
	res, err := u.GetFare(context.Background(), dto.FlightFareRequest{ScheduleID: 7})
	require.NoError(t, err)
	require.Equal(t, int64(7), res.ScheduleID)
}
