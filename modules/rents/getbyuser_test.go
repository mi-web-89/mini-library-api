package rents

import (
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"mini-library-api/pkg/utils"
)

func TestGetByUser_Success(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)
	pagination := utils.Pagination{Page: 1, Limit: 10, Search: "jne", Keyword: "courier"}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "rents"`)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(1)))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "rents" WHERE`)).
		WithArgs(int64(7), "jne%", 10).
		WillReturnRows(rentRows())

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WithArgs(int64(11)).
		WillReturnRows(bookRows())

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs(int64(3)).
		WillReturnRows(categoryRows())

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE`)).
		WithArgs(int64(7)).
		WillReturnRows(userRows())

	rents, err := svc.GetByUser(t.Context(), 7, pagination)
	require.NoError(t, err)
	require.Len(t, rents, 1)
	require.Equal(t, uint(7), rents[0].UserID)
}

func TestGetByUser_Empty(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)
	pagination := utils.Pagination{Page: 1, Limit: 10, Search: "", Keyword: "courier"}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "rents"`)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(0)))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "rents" WHERE`)).
		WithArgs(int64(99), "%", 10).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "book_id", "fee", "courier", "duration", "status",
			"return_time", "returned_at", "created_at", "updated_at", "deleted_at",
		}))

	rents, err := svc.GetByUser(t.Context(), 99, pagination)
	require.NoError(t, err)
	require.Empty(t, rents)
}

func TestGetByUser_FindError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)
	pagination := utils.Pagination{Page: 1, Limit: 10, Search: "jne", Keyword: "courier"}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "rents"`)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(1)))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "rents" WHERE`)).
		WillReturnError(errors.New("find failed"))

	_, err := svc.GetByUser(t.Context(), 7, pagination)
	require.Error(t, err)
	require.Contains(t, err.Error(), "find failed")
}

// Paginate counts every rent before the user filter is applied, and GetByUser
// does not return pagination metadata to the caller. This documents both facts.
func TestGetByUser_CountIsGlobalAndNotReturned(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)
	pagination := utils.Pagination{Page: 1, Limit: 10, Search: "jne", Keyword: "courier"}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "rents"`)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(50)))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "rents" WHERE`)).
		WithArgs(int64(7), "jne%", 10).
		WillReturnRows(rentRows())

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WithArgs(int64(11)).
		WillReturnRows(bookRows())

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs(int64(3)).
		WillReturnRows(categoryRows())

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE`)).
		WithArgs(int64(7)).
		WillReturnRows(userRows())

	_, err := svc.GetByUser(t.Context(), 7, pagination)
	require.NoError(t, err)
	require.Equal(t, int64(0), pagination.TotalRows)
	require.Equal(t, 0, pagination.TotalPages)
}
