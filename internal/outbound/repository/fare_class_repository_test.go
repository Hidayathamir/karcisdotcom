package repository_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/repository"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sampleFareClass() entity.FareClass {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	return entity.FareClass{
		ID: 11, ScheduleID: 1, CabinClass: "ECONOMY", FareBasisCode: "Y",
		BasePriceCents: 850000, TaxCents: 120000, FeeCents: 35000,
		BaggageAllowanceKg: 20, Refundable: true, SeatsLeft: 42,
		CreatedAt: now, UpdatedAt: now,
	}
}

func fareClassColumns() []string {
	return []string{"id", "schedule_id", "cabin_class", "fare_basis_code", "base_price_cents", "tax_cents", "fee_cents", "baggage_allowance_kg", "refundable", "seats_left", "created_at", "updated_at", "deleted_at"}
}

func TestFareClassRepositoryImpl_CreateAndFindByID(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewFareClassRepository(nil)

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectQuery(`INSERT INTO "fare_classes"`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(11))
	sqlMockDB.ExpectCommit()

	fare := sampleFareClass()
	err := repo.Create(context.Background(), gormDB, &fare)
	require.NoError(t, err)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())

	sqlMockDB.ExpectQuery(`SELECT \* FROM "fare_classes" WHERE id = `).
		WithArgs(int64(11), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(fareClassColumns()).
			AddRow(11, 1, "ECONOMY", "Y", 850000, 120000, 35000, 20.0, true, 42, sampleFareClass().CreatedAt, sampleFareClass().UpdatedAt, nil))

	got := entity.FareClass{}
	err = repo.FindByID(context.Background(), gormDB, &got, 11)
	require.NoError(t, err)
	assert.Equal(t, "ECONOMY", got.CabinClass)
	assert.Equal(t, int64(1005000), got.TotalPriceCents())
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}

func TestFareClassRepositoryImpl_FindByIDNotFoundIs404(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewFareClassRepository(nil)

	sqlMockDB.ExpectQuery(`SELECT \* FROM "fare_classes" WHERE id = `).
		WithArgs(int64(999), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(fareClassColumns()))

	got := entity.FareClass{}
	err := repo.FindByID(context.Background(), gormDB, &got, 999)
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestFareClassRepositoryImpl_FindByScheduleID(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewFareClassRepository(nil)

	sqlMockDB.ExpectQuery(`SELECT \* FROM "fare_classes" WHERE schedule_id = `).
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows(fareClassColumns()).
			AddRow(11, 1, "ECONOMY", "Y", 850000, 120000, 35000, 20.0, true, 42, sampleFareClass().CreatedAt, sampleFareClass().UpdatedAt, nil))

	rows := entity.FareClassList{}
	err := repo.FindByScheduleID(context.Background(), gormDB, &rows, 1)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, int64(11), rows[0].ID)
}

func TestFareClassRepositoryImpl_FindByScheduleAndCabinAndFindAll(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewFareClassRepository(nil)

	sqlMockDB.ExpectQuery(`SELECT \* FROM "fare_classes" WHERE schedule_id = \$1 AND cabin_class = \$2 AND fare_basis_code = \$3`).
		WithArgs(int64(1), "ECONOMY", "Y", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(fareClassColumns()).
			AddRow(11, 1, "ECONOMY", "Y", 850000, 120000, 35000, 20.0, true, 42, sampleFareClass().CreatedAt, sampleFareClass().UpdatedAt, nil))

	got := entity.FareClass{}
	err := repo.FindByScheduleAndCabin(context.Background(), gormDB, &got, 1, "ECONOMY", "Y")
	require.NoError(t, err)
	assert.Equal(t, int64(11), got.ID)

	sqlMockDB.ExpectQuery(`SELECT \* FROM "fare_classes"`).
		WillReturnRows(sqlmock.NewRows(fareClassColumns()).
			AddRow(11, 1, "ECONOMY", "Y", 850000, 120000, 35000, 20.0, true, 42, sampleFareClass().CreatedAt, sampleFareClass().UpdatedAt, nil))

	rows := entity.FareClassList{}
	err = repo.FindAll(context.Background(), gormDB, &rows)
	require.NoError(t, err)
	require.Len(t, rows, 1)
}

func TestFareClassRepositoryImpl_TryDecrementSeatsConditional(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewFareClassRepository(nil)

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectExec(`UPDATE "fare_classes" SET "seats_left"=seats_left - \$1 WHERE id = \$2 AND seats_left >= \$3 AND "fare_classes"."deleted_at" IS NULL`).
		WithArgs(2, int64(11), 2).
		WillReturnResult(sqlmock.NewResult(0, 1))
	sqlMockDB.ExpectCommit()

	ok, err := repo.TryDecrementSeats(context.Background(), gormDB, 11, 2)
	require.NoError(t, err)
	assert.True(t, ok, "one row claimed means seats were available")
	require.NoError(t, sqlMockDB.ExpectationsWereMet())

	// The reason a sold-out claim is asserted as zero affected rows with a nil
	// error is because false is the sold-out answer the caller maps to 409.
	gormDB2, sqlMockDB2 := newFakeDB(t)
	repo2 := repository.NewFareClassRepository(nil)
	sqlMockDB2.ExpectBegin()
	sqlMockDB2.ExpectExec(`UPDATE "fare_classes" SET "seats_left"=seats_left - \$1 WHERE id = \$2 AND seats_left >= \$3 AND "fare_classes"."deleted_at" IS NULL`).
		WithArgs(2, int64(11), 2).
		WillReturnResult(sqlmock.NewResult(0, 0))
	sqlMockDB2.ExpectCommit()

	ok, err = repo2.TryDecrementSeats(context.Background(), gormDB2, 11, 2)
	require.NoError(t, err)
	assert.False(t, ok)
	require.NoError(t, sqlMockDB2.ExpectationsWereMet())
}

func TestFareClassRepositoryImpl_ReturnSeats(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewFareClassRepository(nil)

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectExec(`UPDATE "fare_classes" SET "seats_left"=seats_left \+ \$1 WHERE id = \$2 AND "fare_classes"."deleted_at" IS NULL`).
		WithArgs(2, int64(11)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	sqlMockDB.ExpectCommit()

	err := repo.ReturnSeats(context.Background(), gormDB, 11, 2)
	require.NoError(t, err)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())

	// The reason a missing or soft-deleted fare is a no-op success is because
	// wedging cancel/expiry forever would starve the sweeper batch behind it.
	gormDB2, sqlMockDB2 := newFakeDB(t)
	repo2 := repository.NewFareClassRepository(nil)
	sqlMockDB2.ExpectBegin()
	sqlMockDB2.ExpectExec(`UPDATE "fare_classes" SET "seats_left"=seats_left \+ \$1 WHERE id = \$2 AND "fare_classes"."deleted_at" IS NULL`).
		WithArgs(2, int64(999)).
		WillReturnResult(sqlmock.NewResult(0, 0))
	sqlMockDB2.ExpectCommit()

	err = repo2.ReturnSeats(context.Background(), gormDB2, 999, 2)
	require.NoError(t, err, "missing fare return is a no-op, not a wedged cancel")
	require.NoError(t, sqlMockDB2.ExpectationsWereMet())
}
