package books

import (
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"mini-library-api/pkg/utils"
)

func TestGetByCategory_Success(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)
	pagination := utils.Pagination{Page: 1, Limit: 10, Search: "Go", Keyword: "title"}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "books"`)).
		WithArgs(int64(3), "Go%").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(1)))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WithArgs("Go%", int64(3), 10).
		WillReturnRows(bookRows())

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs(int64(3)).
		WillReturnRows(categoryRows())

	result, err := svc.GetByCategory(t.Context(), pagination, 3)
	require.NoError(t, err)
	require.Equal(t, int64(1), result.TotalRows)
	require.Equal(t, 1, result.TotalPages)

	rows, ok := result.Rows.([]Book)
	require.True(t, ok)
	require.Len(t, rows, 1)
	require.Equal(t, uint(3), rows[0].CategoryID)
}

func TestGetByCategory_Empty(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)
	pagination := utils.Pagination{Page: 1, Limit: 10, Search: "", Keyword: "title"}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "books"`)).
		WithArgs(int64(99), "%").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(0)))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WithArgs("%", int64(99), 10).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "title", "description", "publisher", "year", "stock",
			"image_link", "image_id", "category_id", "created_at", "updated_at", "deleted_at",
		}))

	result, err := svc.GetByCategory(t.Context(), pagination, 99)
	require.NoError(t, err)
	require.Equal(t, int64(0), result.TotalRows)

	rows, ok := result.Rows.([]Book)
	require.True(t, ok)
	require.Empty(t, rows)
}

func TestGetByCategory_FindError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)
	pagination := utils.Pagination{Page: 1, Limit: 10, Search: "Go", Keyword: "title"}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "books"`)).
		WithArgs(int64(3), "Go%").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(1)))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WillReturnError(errors.New("find failed"))

	_, err := svc.GetByCategory(t.Context(), pagination, 3)
	require.Error(t, err)
	require.Contains(t, err.Error(), "find failed")
}
