package rents

import (
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"mini-library-api/pkg/utils"
)

func TestGetAll_Success(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)
	pagination := utils.Pagination{Page: 1, Limit: 10, Search: "jne", Keyword: "courier"}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "rents"`)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(1)))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "rents" WHERE`)).
		WithArgs("jne%", 10).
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

	rents, err := svc.GetAll(t.Context(), pagination)
	require.NoError(t, err)
	require.Len(t, rents, 1)
	require.Equal(t, uint(21), rents[0].ID)
	require.Equal(t, "jne", rents[0].Courier)
	require.Equal(t, "user.a", rents[0].User.Username)
	require.Equal(t, "Fiction", rents[0].Book.Category.Name)
}

func TestGetAll_Empty(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)
	pagination := utils.Pagination{Page: 1, Limit: 10, Search: "none", Keyword: "courier"}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "rents"`)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(0)))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "rents" WHERE`)).
		WithArgs("none%", 10).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "book_id", "fee", "courier", "duration", "status",
			"return_time", "returned_at", "created_at", "updated_at", "deleted_at",
		}))

	rents, err := svc.GetAll(t.Context(), pagination)
	require.NoError(t, err)
	require.Empty(t, rents)
}

func TestGetAll_FindError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)
	pagination := utils.Pagination{Page: 1, Limit: 10, Search: "jne", Keyword: "courier"}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "rents"`)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(1)))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "rents" WHERE`)).
		WillReturnError(errors.New("find failed"))

	_, err := svc.GetAll(t.Context(), pagination)
	require.Error(t, err)
	require.Contains(t, err.Error(), "find failed")
}
