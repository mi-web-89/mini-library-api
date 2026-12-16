package rents

import (
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func expectRentPreloads(mock sqlmock.Sqlmock) {
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WithArgs(int64(11)).
		WillReturnRows(bookRows())

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs(int64(3)).
		WillReturnRows(categoryRows())

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE`)).
		WithArgs(int64(7)).
		WillReturnRows(userRows())
}

func expectRentGetByID(mock sqlmock.Sqlmock, status string) {
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "rents" WHERE`)).
		WithArgs(int64(21), 1).
		WillReturnRows(rentRowsWith(21, 7, 11, status))

	expectRentPreloads(mock)
}

func TestUpdate_OnDelivery(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "rents" SET`)).
		WithArgs("on_delivery", sqlmock.AnyArg(), int64(21), "returned", "cancelled").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	expectRentGetByID(mock, "on_delivery")

	rent, err := svc.Update(t.Context(), 21, &UpdateRentRequest{Status: "on_delivery"})
	require.NoError(t, err)
	require.Equal(t, uint(21), rent.ID)
	require.Equal(t, "on_delivery", rent.Status)
	require.Equal(t, "Go in Action", rent.Book.Title)
}

func TestUpdate_ReturnedRestoresStock(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "rents" SET`)).
		WithArgs("returned", sqlmock.AnyArg(), sqlmock.AnyArg(), int64(21), "returned", "cancelled").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "rents" WHERE`)).
		WithArgs(int64(21), 1).
		WillReturnRows(rentRowsWith(21, 7, 11, "rented"))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WithArgs(int64(11), 1).
		WillReturnRows(bookRows())
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "books" SET`)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	expectRentGetByID(mock, "returned")

	rent, err := svc.Update(t.Context(), 21, &UpdateRentRequest{Status: "returned"})
	require.NoError(t, err)
	require.Equal(t, "returned", rent.Status)
}

func TestUpdate_CancelledRestoresStock(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "rents" SET`)).
		WithArgs("cancelled", sqlmock.AnyArg(), int64(21), "returned", "cancelled").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "rents" WHERE`)).
		WithArgs(int64(21), 1).
		WillReturnRows(rentRowsWith(21, 7, 11, "pending"))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WithArgs(int64(11), 1).
		WillReturnRows(bookRows())
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "books" SET`)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	expectRentGetByID(mock, "cancelled")

	rent, err := svc.Update(t.Context(), 21, &UpdateRentRequest{Status: "cancelled"})
	require.NoError(t, err)
	require.Equal(t, "cancelled", rent.Status)
}

func TestUpdate_AlreadyReturned(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	mock.MatchExpectationsInOrder(true)
	svc := New(gormDB)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "rents" SET`)).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()

	_, err := svc.Update(t.Context(), 21, &UpdateRentRequest{Status: "returned"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "already returned")
}

func TestUpdate_UpdateError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	mock.MatchExpectationsInOrder(true)
	svc := New(gormDB)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "rents" SET`)).
		WillReturnError(errors.New("update failed"))
	mock.ExpectRollback()

	_, err := svc.Update(t.Context(), 21, &UpdateRentRequest{Status: "on_delivery"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "update failed")
}

func TestUpdate_BookLookupError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	mock.MatchExpectationsInOrder(true)
	svc := New(gormDB)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "rents" SET`)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "rents" WHERE`)).
		WithArgs(int64(21), 1).
		WillReturnRows(rentRowsWith(21, 7, 11, "rented"))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WithArgs(int64(11), 1).
		WillReturnError(errors.New("book lookup failed"))
	mock.ExpectRollback()

	_, err := svc.Update(t.Context(), 21, &UpdateRentRequest{Status: "returned"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "book lookup failed")
}

func TestUpdate_GetAfterCommitError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "rents" SET`)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "rents" WHERE`)).
		WithArgs(int64(21), 1).
		WillReturnError(gorm.ErrRecordNotFound)

	_, err := svc.Update(t.Context(), 21, &UpdateRentRequest{Status: "on_delivery"})
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

// BUG-13: sqlmock accepts any status string; the enum is enforced only by PostgreSQL.
func TestUpdate_InvalidStatus(t *testing.T) {
	t.Skip("BUG-13: invalid status needs a real PostgreSQL enum (integration test)")
}

func TestUpdate_RentLookupError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "rents" SET`)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "rents" WHERE`)).
		WithArgs(int64(21), 1).
		WillReturnError(errors.New("rent lookup failed"))
	mock.ExpectRollback()

	_, err := svc.Update(t.Context(), 21, &UpdateRentRequest{Status: "returned"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "rent lookup failed")
}

func TestUpdate_StockUpdateError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "rents" SET`)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "rents" WHERE`)).
		WithArgs(int64(21), 1).
		WillReturnRows(rentRowsWith(21, 7, 11, "rented"))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WithArgs(int64(11), 1).
		WillReturnRows(bookRows())
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "books" SET`)).
		WillReturnError(errors.New("stock update failed"))
	mock.ExpectRollback()

	_, err := svc.Update(t.Context(), 21, &UpdateRentRequest{Status: "returned"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "stock update failed")
}
