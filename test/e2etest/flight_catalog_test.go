package e2etest

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/dependency_injection"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/stretchr/testify/require"
)

// TestFlightCatalogSeedIsQueryableAfterMigrateAndSeed verifies F2 acceptance:
// after migrate+seed, seeded airport/airline/schedule/fare rows are queryable
// through the repositories. No HTTP endpoint exists yet, so this is a direct
// DB/repository check.
func TestFlightCatalogSeedIsQueryableAfterMigrateAndSeed(t *testing.T) {
	applyFlightCatalogSeed(t)

	repos := dependency_injection.SetupRepositories(cfg)
	ctx := context.Background()

	airport := &entity.Airport{}
	require.NoError(t, repos.AirportRepository.FindByCode(ctx, db, airport, "CGK"))
	require.Equal(t, "Jakarta", airport.City)
	require.NotZero(t, airport.ID)

	departure, err := time.Parse(time.RFC3339, "2026-12-20T08:00:00+07:00")
	require.NoError(t, err)

	schedule := &entity.FlightSchedule{}
	require.NoError(t, repos.FlightScheduleRepository.FindByFlightNumberAndDeparture(ctx, db, schedule, "GA401", departure.In(time.UTC)))
	require.Equal(t, "CGK", schedule.OriginCode)
	require.Equal(t, "DPS", schedule.DestinationCode)
	require.True(t, schedule.ArrivalAt.After(schedule.DepartureAt))

	route := &entity.FlightScheduleList{}
	require.NoError(t, repos.FlightScheduleRepository.FindByRoute(ctx, db, route, "CGK", "DPS"))
	require.NotEmpty(t, *route)

	airline := &entity.Airline{}
	require.NoError(t, repos.AirlineRepository.FindByCode(ctx, db, airline, "GA"))
	require.Equal(t, "Garuda Indonesia", airline.Name)

	fares := &entity.FareClassList{}
	require.NoError(t, repos.FareClassRepository.FindByScheduleID(ctx, db, fares, schedule.ID))
	require.Len(t, *fares, 2)
	for _, fare := range *fares {
		require.Equal(t, fare.BasePriceCents+fare.TaxCents+fare.FeeCents, fare.TotalPriceCents())
		require.GreaterOrEqual(t, fare.SeatsLeft, 0)
		require.NotEmpty(t, fare.CabinClass)
	}
}

// applyFlightCatalogSeed runs only the flight-catalog seed file (idempotent).
// TestMain already applies migrations; running the full seed set here would
// duplicate the user seed rows, which have no unique constraint.
func applyFlightCatalogSeed(t *testing.T) {
	t.Helper()

	content, err := os.ReadFile("../../db/seeds/002_seed_flight_catalog.sql")
	require.NoError(t, err)

	up := string(content)
	if idx := strings.Index(up, "-- +migrate Up"); idx >= 0 {
		up = up[idx+len("-- +migrate Up"):]
	}
	if idx := strings.Index(up, "-- +migrate Down"); idx >= 0 {
		up = up[:idx]
	}
	require.NoError(t, db.Exec(up).Error)
}
