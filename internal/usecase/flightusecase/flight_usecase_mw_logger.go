package flightusecase

import (
	"context"

	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/pkg/logkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/telemetry"
	"github.com/sirupsen/logrus"
)

var _ FlightUsecase = &FlightUsecaseMwLogger{}

type FlightUsecaseMwLogger struct {
	Next FlightUsecase
}

func NewFlightUsecaseMwLogger(next FlightUsecase) *FlightUsecaseMwLogger {
	return &FlightUsecaseMwLogger{
		Next: next,
	}
}

func (u *FlightUsecaseMwLogger) GetFare(ctx context.Context, req dto.FlightFareRequest) (dto.FlightFareResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.GetFare(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}

func (u *FlightUsecaseMwLogger) SearchFlights(ctx context.Context, req dto.FlightSearchRequest) (dto.FlightSearchResponse, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := u.Next.SearchFlights(ctx, req)
	telemetry.RecordError(span, err)

	fields := logrus.Fields{
		"req": req,
		"res": res,
	}
	logkit.LogMw(ctx, fields, err)

	return res, err
}
