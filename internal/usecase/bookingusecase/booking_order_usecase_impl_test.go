package bookingusecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func sampleOrderBooking() entity.Booking {
	b := sampleBooking()
	dep := time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)
	b.AirlineCode = "GA"
	b.FlightNumber = "GA401"
	b.OriginCode = "CGK"
	b.DestinationCode = "DPS"
	b.DepartureAt = dep
	b.ArrivalAt = dep.Add(3 * time.Hour)
	b.CabinClass = "ECONOMY"
	b.FareBasisCode = "Y"
	b.BasePriceCents = 850000
	b.TaxCents = 120000
	b.FeeCents = 35000
	b.TotalPerPassengerCents = 1005000
	b.TotalPriceCents = 2010000
	b.Status = entity.BookingStatusPendingPayment
	b.PaymentStatus = entity.BookingPaymentStatusUnpaid
	return b
}

func TestListOrders_OwnOrdersPaginated(t *testing.T) {
	u, bookingRepo, _, _ := newBookingPassengerUsecase(t)

	bookingRepo.ListByUserIDFunc = func(ctx context.Context, db *gorm.DB, rows *entity.BookingList, count *int64, userID int64, status string, page, size int) error {
		require.Equal(t, int64(5), userID)
		assert.Equal(t, "", status)
		assert.Equal(t, 1, page)
		assert.Equal(t, 20, size)
		paid := sampleOrderBooking()
		paid.Code = "PAIDCODE01"
		paid.Status = entity.BookingStatusPaid
		paid.PaymentStatus = entity.BookingPaymentStatusPaid
		pending := sampleOrderBooking()
		pending.Code = "PENDCODE01"
		*rows = entity.BookingList{paid, pending}
		*count = 2
		return nil
	}

	res, err := u.ListOrders(context.Background(), dto.ListOrdersRequest{UserID: 5})
	require.NoError(t, err)

	assert.Equal(t, "", res.Status)
	assert.Equal(t, 1, res.Page)
	assert.Equal(t, 20, res.Size)
	assert.Equal(t, int64(2), res.TotalItem)
	assert.Equal(t, int64(1), res.TotalPage)
	require.Len(t, res.Orders, 2)
	assert.Equal(t, "PAIDCODE01", res.Orders[0].Code)
	assert.Equal(t, "PAID", res.Orders[0].Status)
	assert.Equal(t, "ISSUED", res.Orders[0].TicketStatus)
	assert.Equal(t, "PAIDCODE01", res.Orders[0].QRPayload)
	assert.Equal(t, "PENDCODE01", res.Orders[1].Code)
	assert.Equal(t, "PENDING_PAYMENT", res.Orders[1].Status)
	assert.Equal(t, "NOT_ISSUED", res.Orders[1].TicketStatus)
	assert.Empty(t, res.Orders[1].QRPayload)
	assert.Equal(t, int64(2010000), res.Orders[0].TotalPriceCents)
}

func TestListOrders_StatusFilterNormalizedAndPageDefaults(t *testing.T) {
	u, bookingRepo, _, _ := newBookingPassengerUsecase(t)

	bookingRepo.ListByUserIDFunc = func(ctx context.Context, db *gorm.DB, rows *entity.BookingList, count *int64, userID int64, status string, page, size int) error {
		require.Equal(t, int64(9), userID)
		assert.Equal(t, "PAID", status)
		assert.Equal(t, 2, page)
		assert.Equal(t, 2, size)
		*rows = entity.BookingList{sampleOrderBooking()}
		*count = 3
		return nil
	}

	res, err := u.ListOrders(context.Background(), dto.ListOrdersRequest{UserID: 9, Status: " paid ", Page: 2, Size: 2})
	require.NoError(t, err)

	assert.Equal(t, "PAID", res.Status)
	assert.Equal(t, 2, res.Page)
	assert.Equal(t, 2, res.Size)
	assert.Equal(t, int64(3), res.TotalItem)
	assert.Equal(t, int64(2), res.TotalPage)
}

func TestListOrders_EmptyHasZeroPages(t *testing.T) {
	u, bookingRepo, _, _ := newBookingPassengerUsecase(t)

	bookingRepo.ListByUserIDFunc = func(ctx context.Context, db *gorm.DB, rows *entity.BookingList, count *int64, userID int64, status string, page, size int) error {
		*rows = entity.BookingList{}
		*count = 0
		return nil
	}

	res, err := u.ListOrders(context.Background(), dto.ListOrdersRequest{UserID: 5})
	require.NoError(t, err)
	assert.Empty(t, res.Orders)
	assert.Equal(t, int64(0), res.TotalItem)
	assert.Equal(t, int64(0), res.TotalPage)
}

func TestListOrders_InvalidInputs(t *testing.T) {
	u, bookingRepo, _, _ := newBookingPassengerUsecase(t)
	// The reason an invalid request must never reach the repository is because validation fails before any query runs
	bookingRepo.ListByUserIDFunc = func(ctx context.Context, db *gorm.DB, rows *entity.BookingList, count *int64, userID int64, status string, page, size int) error {
		t.Fatal("must not query for an invalid request")
		return nil
	}

	for _, tc := range []struct {
		name string
		req  dto.ListOrdersRequest
	}{
		{"no user", dto.ListOrdersRequest{}},
		{"bad status", dto.ListOrdersRequest{UserID: 5, Status: "BANANA"}},
		{"bad page", dto.ListOrdersRequest{UserID: 5, Page: -1}},
		{"bad size", dto.ListOrdersRequest{UserID: 5, Size: 101}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, err := u.ListOrders(context.Background(), tc.req)
			require.Error(t, err)
			assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
			assert.Empty(t, res.Orders)
		})
	}
}

func TestGetOrder_OwnOrderDetail(t *testing.T) {
	u, bookingRepo, passengerRepo, _ := newBookingPassengerUsecase(t)

	bookingRepo.FindByCodeAndUserIDFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		require.Equal(t, "ABC123XYZ9", code)
		require.Equal(t, int64(5), userID)
		row := sampleOrderBooking()
		row.Status = entity.BookingStatusPaid
		row.PaymentStatus = entity.BookingPaymentStatusPaid
		row.PaymentAmountCents = row.TotalPriceCents
		paidAt := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
		row.PaidAt = &paidAt
		*booking = row
		return nil
	}
	passengerRepo.ListByBookingIDFunc = func(ctx context.Context, db *gorm.DB, rows *entity.BookingPassengerList, bookingID int64) error {
		require.Equal(t, int64(7), bookingID)
		*rows = entity.BookingPassengerList{
			{ID: 1, BookingID: 7, Type: entity.PassengerTypeAdult, Title: "MR", FirstName: "Eko", LastName: "Khannedy"},
		}
		return nil
	}

	res, err := u.GetOrder(context.Background(), 5, "ABC123XYZ9")
	require.NoError(t, err)

	assert.Equal(t, "ABC123XYZ9", res.Code)
	assert.Equal(t, "PAID", res.Status)
	assert.Equal(t, "PAID", res.PaymentStatus)
	assert.Equal(t, "GA401", res.FlightNumber)
	assert.Equal(t, "CGK", res.OriginCode)
	assert.Equal(t, "DPS", res.DestinationCode)
	assert.Equal(t, int64(850000), res.BasePriceCents)
	assert.Equal(t, int64(120000), res.TaxCents)
	assert.Equal(t, int64(35000), res.FeeCents)
	assert.Equal(t, int64(1005000), res.TotalPerPassengerCents)
	assert.Equal(t, int64(2010000), res.TotalPriceCents)
	assert.Equal(t, int64(2010000), res.PaymentAmountCents)
	require.NotNil(t, res.PaidAt)
	assert.Equal(t, "ISSUED", res.TicketStatus)
	assert.Equal(t, "ABC123XYZ9", res.QRPayload)
	require.Len(t, res.Passengers, 1)
	assert.Equal(t, "Eko", res.Passengers[0].FirstName)
}

func TestGetOrder_UnpaidHasNoTicket(t *testing.T) {
	for _, tc := range []struct {
		name   string
		modify func(*entity.Booking)
	}{
		{
			name:   "pending unpaid",
			modify: func(b *entity.Booking) {},
		},
		{
			name: "paid status but payment not paid",
			modify: func(b *entity.Booking) {
				b.Status = entity.BookingStatusPaid
			},
		},
		{
			name: "pending status but payment paid",
			modify: func(b *entity.Booking) {
				b.PaymentStatus = entity.BookingPaymentStatusPaid
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u, bookingRepo, passengerRepo, _ := newBookingPassengerUsecase(t)

			bookingRepo.FindByCodeAndUserIDFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
				row := sampleOrderBooking()
				tc.modify(&row)
				*booking = row
				return nil
			}
			passengerRepo.ListByBookingIDFunc = func(ctx context.Context, db *gorm.DB, rows *entity.BookingPassengerList, bookingID int64) error {
				*rows = entity.BookingPassengerList{}
				return nil
			}

			res, err := u.GetOrder(context.Background(), 5, "ABC123XYZ9")
			require.NoError(t, err)
			assert.Equal(t, "NOT_ISSUED", res.TicketStatus)
			assert.Empty(t, res.QRPayload)
		})
	}
}

func TestGetOrder_OtherUserBookingIs404(t *testing.T) {
	u, bookingRepo, passengerRepo, _ := newBookingPassengerUsecase(t)

	bookingRepo.FindByCodeAndUserIDFunc = func(ctx context.Context, db *gorm.DB, booking *entity.Booking, code string, userID int64) error {
		return errkit.SetCode(errors.New("record not found"), http.StatusNotFound)
	}
	passengerRepo.ListByBookingIDFunc = func(ctx context.Context, db *gorm.DB, rows *entity.BookingPassengerList, bookingID int64) error {
		t.Fatal("must not list passengers for another user's order")
		return nil
	}

	res, err := u.GetOrder(context.Background(), 6, "ABC123XYZ9")
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
	assert.Empty(t, res.Code)
}

func TestGetOrder_InvalidInputs(t *testing.T) {
	u, _, _, _ := newBookingPassengerUsecase(t)

	for _, tc := range []struct {
		userID int64
		code   string
	}{
		{0, "ABC123XYZ9"},
		{5, ""},
		{5, "   "},
	} {
		_, err := u.GetOrder(context.Background(), tc.userID, tc.code)
		require.Error(t, err)
		assert.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)
	}
}
