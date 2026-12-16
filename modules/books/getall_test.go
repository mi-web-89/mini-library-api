package books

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
	pagination := utils.Pagination{Page: 1, Limit: 10, Search: "Go", Keyword: "title"}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "books"`)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(1)))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WithArgs("Go%", 10).
		WillReturnRows(bookRows())

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs(int64(3)).
		WillReturnRows(categoryRows())

	result, err := svc.GetAll(t.Context(), pagination)
	require.NoError(t, err)
	require.Equal(t, int64(1), result.TotalRows)
	require.Equal(t, 1, result.TotalPages)

	rows, ok := result.Rows.([]Book)
	require.True(t, ok)
	require.Len(t, rows, 1)
	require.Equal(t, "Go in Action", rows[0].Title)
	require.Equal(t, "Fiction", rows[0].Category.Name)
}

func TestGetAll_Empty(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)
	pagination := utils.Pagination{Page: 1, Limit: 10, Search: "Rust", Keyword: "title"}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "books"`)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(0)))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WithArgs("Rust%", 10).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "title", "description", "publisher", "year", "stock",
			"image_link", "image_id", "category_id", "created_at", "updated_at", "deleted_at",
		}))

	result, err := svc.GetAll(t.Context(), pagination)
	require.NoError(t, err)
	require.Equal(t, int64(0), result.TotalRows)
	require.Equal(t, 0, result.TotalPages)

	rows, ok := result.Rows.([]Book)
	require.True(t, ok)
	require.Empty(t, rows)
}

func TestGetAll_FindError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)
	pagination := utils.Pagination{Page: 1, Limit: 10, Search: "Go", Keyword: "title"}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "books"`)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(1)))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WillReturnError(errors.New("find failed"))

	_, err := svc.GetAll(t.Context(), pagination)
	require.Error(t, err)
	require.Contains(t, err.Error(), "find failed")
}
