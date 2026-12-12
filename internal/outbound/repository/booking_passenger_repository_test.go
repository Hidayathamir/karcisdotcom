package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func passengerColumns() []string {
	return []string{"id", "booking_id", "type", "title", "first_name", "last_name", "id_number", "created_at", "updated_at", "deleted_at"}
}

func TestBookingPassengerRepositoryImpl_CreateBatchAndList(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewBookingPassengerRepository(nil)
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

	passengers := entity.BookingPassengerList{
		{BookingID: 7, Type: entity.PassengerTypeAdult, Title: "MR", FirstName: "Eko", LastName: "Khannedy", IDNumber: "3271010101800001"},
		{BookingID: 7, Type: entity.PassengerTypeChild, Title: "MISS", FirstName: "Sari", LastName: "Khannedy"},
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectQuery(`INSERT INTO "booking_passengers"`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1).AddRow(2))
	sqlMockDB.ExpectCommit()

	err := repo.CreateBatch(context.Background(), gormDB, &passengers)
	require.NoError(t, err)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())

	sqlMockDB.ExpectQuery(`SELECT \* FROM "booking_passengers" WHERE booking_id = `).
		WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows(passengerColumns()).
			AddRow(1, 7, "ADULT", "MR", "Eko", "Khannedy", "3271010101800001", now, now, nil).
			AddRow(2, 7, "CHILD", "MISS", "Sari", "Khannedy", "", now, now, nil))

	rows := entity.BookingPassengerList{}
	err = repo.ListByBookingID(context.Background(), gormDB, &rows, 7)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	assert.Equal(t, "Eko", rows[0].FirstName)
	assert.Equal(t, entity.PassengerTypeChild, rows[1].Type)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}

func TestBookingPassengerRepositoryImpl_CountByBookingID(t *testing.T) {
	gormDB, sqlMockDB := newFakeDB(t)
	repo := repository.NewBookingPassengerRepository(nil)

	sqlMockDB.ExpectQuery(`SELECT count\(\*\) FROM "booking_passengers" WHERE booking_id = `).
		WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))

	var count int64
	err := repo.CountByBookingID(context.Background(), gormDB, &count, 7)
	require.NoError(t, err)
	assert.Equal(t, int64(2), count)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}
