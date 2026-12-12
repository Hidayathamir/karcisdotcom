package repository_test

import (
	"context"
	"database/sql/driver"
	"errors"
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

func sampleBookingRow() entity.Booking {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	dep := time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)
	fareClassID := int64(11)
	return entity.Booking{
		ID: 7, Code: "ABC123XYZ9", UserID: 5, ScheduleID: 1, FareClassID: &fareClassID,
		AirlineCode: "GA", FlightNumber: "GA401", OriginCode: "CGK", DestinationCode: "DPS",
		DepartureAt: dep, ArrivalAt: dep.Add(175 * time.Minute),
		CabinClass: "ECONOMY", FareBasisCode: "Y",
		BasePriceCents: 850000, TaxCents: 120000, FeeCents: 35000,
		TotalPerPassengerCents: 1005000, TotalPriceCents: 2010000, PassengerCount: 2,
		Status: entity.BookingStatusPendingPayment, PaymentStatus: entity.BookingPaymentStatusUnpaid,
		HoldExpiresAt: now.Add(15 * time.Minute), CreatedAt: now, UpdatedAt: now,
	}
}

func bookingColumns() []string {
	return []string{
		"id", "code", "user_id", "schedule_id", "fare_class_id", "airline_code", "flight_number",
		"origin_code", "destination_code", "departure_at", "arrival_at", "cabin_class", "fare_basis_code",
		"base_price_cents", "tax_cents", "fee_cents", "total_per_passenger_cents", "total_price_cents",
		"passenger_count", "status", "payment_status", "payment_amount_cents", "paid_at",
		"cancel_reason", "cancelled_at", "refund_amount_cents", "refunded_at",
		"hold_expires_at", "created_at", "updated_at", "deleted_at",
	}
}

func TestBookingRepositoryImpl_CreateAndUpdate(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewBookingRepository(nil)

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectQuery(`INSERT INTO "bookings"`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))
	sqlMockDB.ExpectCommit()

	booking := sampleBookingRow()
	err := repo.Create(context.Background(), gormDB, &booking)
	require.NoError(t, err)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())

	booking.Status = entity.BookingStatusPaid
	booking.PaymentStatus = entity.BookingPaymentStatusPaid
	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectExec(`UPDATE "bookings" SET`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	sqlMockDB.ExpectCommit()

	err = repo.Update(context.Background(), gormDB, &booking)
	require.NoError(t, err)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}

func TestBookingRepositoryImpl_FindByCodeAndUserID(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewBookingRepository(nil)
	row := sampleBookingRow()

	sqlMockDB.ExpectQuery(`SELECT \* FROM "bookings" WHERE code = \$1 AND user_id = \$2`).
		WithArgs("ABC123XYZ9", int64(5), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(bookingColumns()).
			AddRow(row.ID, row.Code, row.UserID, row.ScheduleID, 11, row.AirlineCode, row.FlightNumber,
				row.OriginCode, row.DestinationCode, row.DepartureAt, row.ArrivalAt, row.CabinClass, row.FareBasisCode,
				row.BasePriceCents, row.TaxCents, row.FeeCents, row.TotalPerPassengerCents, row.TotalPriceCents,
				row.PassengerCount, "PENDING_PAYMENT", "UNPAID", 0, nil,
				"", nil, 0, nil,
				row.HoldExpiresAt, row.CreatedAt, row.UpdatedAt, nil))

	got := entity.Booking{}
	err := repo.FindByCodeAndUserID(context.Background(), gormDB, &got, "ABC123XYZ9", 5)
	require.NoError(t, err)
	assert.Equal(t, "ABC123XYZ9", got.Code)
	assert.Equal(t, int64(5), got.UserID)
	assert.Equal(t, entity.BookingStatusPendingPayment, got.Status)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}

func TestBookingRepositoryImpl_FindByCodeAndUserIDNotFoundIs404(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewBookingRepository(nil)

	sqlMockDB.ExpectQuery(`SELECT \* FROM "bookings" WHERE code = \$1 AND user_id = \$2`).
		WithArgs("ZZZZZZZZZZ", int64(6), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(bookingColumns()))

	got := entity.Booking{}
	err := repo.FindByCodeAndUserID(context.Background(), gormDB, &got, "ZZZZZZZZZZ", 6)
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestBookingRepositoryImpl_FindByCodeAndUserIDInfraErrorStays5xx(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewBookingRepository(nil)

	sqlMockDB.ExpectQuery(`SELECT \* FROM "bookings" WHERE code = \$1 AND user_id = \$2`).
		WithArgs("ABC123XYZ9", int64(5), sqlmock.AnyArg()).
		WillReturnError(errors.New("connection refused"))

	got := entity.Booking{}
	err := repo.FindByCodeAndUserID(context.Background(), gormDB, &got, "ABC123XYZ9", 5)
	require.Error(t, err)
	assert.NotEqual(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestBookingRepositoryImpl_ListByUserID(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewBookingRepository(nil)
	row := sampleBookingRow()

	// The reason Count first, then the page query with LIMIT/OFFSET.
	sqlMockDB.ExpectQuery(`SELECT count\(\*\) FROM "bookings" WHERE user_id = `).
		WithArgs(int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	sqlMockDB.ExpectQuery(`SELECT \* FROM "bookings" WHERE user_id = `).
		WithArgs(int64(5), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(bookingColumns()).
			AddRow(row.ID, row.Code, row.UserID, row.ScheduleID, 11, row.AirlineCode, row.FlightNumber,
				row.OriginCode, row.DestinationCode, row.DepartureAt, row.ArrivalAt, row.CabinClass, row.FareBasisCode,
				row.BasePriceCents, row.TaxCents, row.FeeCents, row.TotalPerPassengerCents, row.TotalPriceCents,
				row.PassengerCount, "PENDING_PAYMENT", "UNPAID", 0, nil,
				"", nil, 0, nil,
				row.HoldExpiresAt, row.CreatedAt, row.UpdatedAt, nil))

	rows := entity.BookingList{}
	var count int64
	err := repo.ListByUserID(context.Background(), gormDB, &rows, &count, 5, "", 1, 20)
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)
	require.Len(t, rows, 1)
	assert.Equal(t, "ABC123XYZ9", rows[0].Code)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}

func TestBookingRepositoryImpl_ListByUserIDStatusFilter(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewBookingRepository(nil)

	sqlMockDB.ExpectQuery(`SELECT count\(\*\) FROM "bookings" WHERE user_id = \$1 AND status = \$2`).
		WithArgs(int64(5), "PAID").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	sqlMockDB.ExpectQuery(`SELECT \* FROM "bookings" WHERE user_id = \$1 AND status = \$2`).
		WithArgs(int64(5), "PAID", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(bookingColumns()))

	rows := entity.BookingList{}
	var count int64
	err := repo.ListByUserID(context.Background(), gormDB, &rows, &count, 5, "PAID", 2, 2)
	require.NoError(t, err)
	assert.Equal(t, int64(0), count)
	assert.Empty(t, rows)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}

func bookingRowArgs(row entity.Booking) []driver.Value {
	return []driver.Value{
		row.ID, row.Code, row.UserID, row.ScheduleID, 11, row.AirlineCode, row.FlightNumber,
		row.OriginCode, row.DestinationCode, row.DepartureAt, row.ArrivalAt, row.CabinClass, row.FareBasisCode,
		row.BasePriceCents, row.TaxCents, row.FeeCents, row.TotalPerPassengerCents, row.TotalPriceCents,
		row.PassengerCount, "PENDING_PAYMENT", "UNPAID", 0, nil,
		"", nil, 0, nil,
		row.HoldExpiresAt, row.CreatedAt, row.UpdatedAt, nil,
	}
}

func TestBookingRepositoryImpl_FindByCode(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewBookingRepository(nil)
	row := sampleBookingRow()

	sqlMockDB.ExpectQuery(`SELECT \* FROM "bookings" WHERE code = `).
		WithArgs("ABC123XYZ9", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(bookingColumns()).AddRow(bookingRowArgs(row)...))

	got := entity.Booking{}
	err := repo.FindByCode(context.Background(), gormDB, &got, "ABC123XYZ9")
	require.NoError(t, err)
	assert.Equal(t, "ABC123XYZ9", got.Code)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}

func TestBookingRepositoryImpl_FindByCodeAndUserIDForUpdateLocksRow(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewBookingRepository(nil)
	row := sampleBookingRow()

	sqlMockDB.ExpectQuery(`SELECT \* FROM "bookings" WHERE code = \$1 AND user_id = \$2.*FOR UPDATE`).
		WithArgs("ABC123XYZ9", int64(5), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows(bookingColumns()).AddRow(bookingRowArgs(row)...))

	got := entity.Booking{}
	err := repo.FindByCodeAndUserIDForUpdate(context.Background(), gormDB, &got, "ABC123XYZ9", 5)
	require.NoError(t, err)
	assert.Equal(t, int64(5), got.UserID)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}
