package rents

import (
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func expectBookForRent(mock sqlmock.Sqlmock, bookID int64) *sqlmock.ExpectedQuery {
	return mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WithArgs(bookID).
		WillReturnRows(bookRows())
}

func expectRentInsert(mock sqlmock.Sqlmock, req *RentRequest, bookID int64) *sqlmock.ExpectedQuery {
	return mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "rents"`)).
		WithArgs(
			int64(req.UserId), bookID, req.Fee, req.Courier, int64(req.Duration),
			"pending", req.ReturnTime, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
		).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(21)))
}

func expectBookRefresh(mock sqlmock.Sqlmock, bookID int64) *sqlmock.ExpectedQuery {
	return mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WithArgs(bookID, bookID, 1).
		WillReturnRows(bookRows())
}

func TestCreate_Success(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	mock.MatchExpectationsInOrder(true)
	svc := New(gormDB)
	req := rentRequest()

	mock.ExpectBegin()
	expectBookForRent(mock, int64(11))
	expectRentInsert(mock, req, int64(11))
	expectBookRefresh(mock, int64(11))
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "books" SET`)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err := svc.Create(t.Context(), req)
	require.NoError(t, err)
}

func TestCreate_TwoBooks(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	mock.MatchExpectationsInOrder(true)
	svc := New(gormDB)
	req := rentRequest()
	req.Books = []uint{11, 12}

	mock.ExpectBegin()
	for _, bookID := range []int64{11, 12} {
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
			WithArgs(bookID).
			WillReturnRows(bookRowsWithStock(bookID, 2))
		expectRentInsert(mock, req, bookID)
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
			WithArgs(bookID, bookID, 1).
			WillReturnRows(bookRowsWithStock(bookID, 2))
		mock.ExpectExec(regexp.QuoteMeta(`UPDATE "books" SET`)).
			WillReturnResult(sqlmock.NewResult(0, 1))
	}
	mock.ExpectCommit()

	err := svc.Create(t.Context(), req)
	require.NoError(t, err)
}

func TestCreate_BookQueryError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	mock.MatchExpectationsInOrder(true)
	svc := New(gormDB)

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WillReturnError(errors.New("book query failed"))
	mock.ExpectRollback()

	err := svc.Create(t.Context(), rentRequest())
	require.Error(t, err)
	require.Contains(t, err.Error(), "book query failed")
}

func TestCreate_InsertRentError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	mock.MatchExpectationsInOrder(true)
	svc := New(gormDB)
	req := rentRequest()

	mock.ExpectBegin()
	expectBookForRent(mock, int64(11))
	expectRentInsert(mock, req, int64(11)).
		WillReturnError(errors.New("insert rent failed"))
	mock.ExpectRollback()

	err := svc.Create(t.Context(), req)
	require.Error(t, err)
	require.Contains(t, err.Error(), "insert rent failed")
}

func TestCreate_BookRefreshError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	mock.MatchExpectationsInOrder(true)
	svc := New(gormDB)
	req := rentRequest()

	mock.ExpectBegin()
	expectBookForRent(mock, int64(11))
	expectRentInsert(mock, req, int64(11))
	expectBookRefresh(mock, int64(11)).
		WillReturnError(errors.New("refresh failed"))
	mock.ExpectRollback()

	err := svc.Create(t.Context(), req)
	require.Error(t, err)
	require.Contains(t, err.Error(), "refresh failed")
}

func TestCreate_UpdateStockError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	mock.MatchExpectationsInOrder(true)
	svc := New(gormDB)
	req := rentRequest()

	mock.ExpectBegin()
	expectBookForRent(mock, int64(11))
	expectRentInsert(mock, req, int64(11))
	expectBookRefresh(mock, int64(11))
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "books" SET`)).
		WillReturnError(errors.New("update stock failed"))
	mock.ExpectRollback()

	err := svc.Create(t.Context(), req)
	require.Error(t, err)
	require.Contains(t, err.Error(), "update stock failed")
}

// BUG-01: Find on a missing or out-of-stock book returns no error, so Create
// continues with book.ID == 0 instead of rejecting the request.
func TestCreate_BookNotFound(t *testing.T) {
	t.Skip("BUG-01: missing/out-of-stock book is not rejected")
}

// BUG-02: an empty Books slice passes validation and commits no rows.
func TestCreate_EmptyBooks(t *testing.T) {
	t.Skip("BUG-02: empty books slice is not rejected")
}

// BUG-06: stock 1 is not decremented to 0 because Updates skips zero values.
func TestCreate_StockOne(t *testing.T) {
	t.Skip("BUG-06: Update skips stock=0")
}
