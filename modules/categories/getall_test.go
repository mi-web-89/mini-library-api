package categories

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
	pagination := utils.Pagination{Page: 1, Limit: 10, Search: "Fic", Keyword: "name"}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "categories"`)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(2)))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs("Fic%", 10).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "name", "description", "created_at", "updated_at", "deleted_at",
		}).
			AddRow(int64(3), "Fiction", "Buku fiksi", nil, nil, nil).
			AddRow(int64(4), "Fic Science", "Buku science", nil, nil, nil))

	result, err := svc.GetAll(t.Context(), pagination)
	require.NoError(t, err)
	require.Equal(t, int64(2), result.TotalRows)
	require.Equal(t, 1, result.TotalPages)

	rows, ok := result.Rows.([]Category)
	require.True(t, ok)
	require.Len(t, rows, 2)
	require.Equal(t, "Fiction", rows[0].Name)
}

func TestGetAll_Empty(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)
	pagination := utils.Pagination{Page: 1, Limit: 10, Search: "None", Keyword: "name"}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "categories"`)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(0)))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs("None%", 10).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "name", "description", "created_at", "updated_at", "deleted_at",
		}))

	result, err := svc.GetAll(t.Context(), pagination)
	require.NoError(t, err)
	require.Equal(t, int64(0), result.TotalRows)
	require.Equal(t, 0, result.TotalPages)

	rows, ok := result.Rows.([]Category)
	require.True(t, ok)
	require.Empty(t, rows)
}

func TestGetAll_FindError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)
	pagination := utils.Pagination{Page: 1, Limit: 10, Search: "Fic", Keyword: "name"}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "categories"`)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(2)))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WillReturnError(errors.New("find failed"))

	_, err := svc.GetAll(t.Context(), pagination)
	require.Error(t, err)
	require.Contains(t, err.Error(), "find failed")
}

// Paginate ignores the Count error. This test documents the current behavior.
func TestGetAll_CountErrorIgnored(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)
	pagination := utils.Pagination{Page: 1, Limit: 10, Search: "Fic", Keyword: "name"}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "categories"`)).
		WillReturnError(errors.New("count failed"))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs("Fic%", 10).
		WillReturnRows(categoryRows())

	result, err := svc.GetAll(t.Context(), pagination)
	require.NoError(t, err)
	require.Equal(t, int64(0), result.TotalRows)
}

// Paginate runs Count before applying the search scope, so TotalRows is the
// global table count rather than the filtered count.
func TestGetAll_TotalCountIgnoresSearch(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)
	pagination := utils.Pagination{Page: 1, Limit: 10, Search: "Fic", Keyword: "name"}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "categories"`)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(50)))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs("Fic%", 10).
		WillReturnRows(categoryRows())

	result, err := svc.GetAll(t.Context(), pagination)
	require.NoError(t, err)
	require.Equal(t, int64(50), result.TotalRows)
	require.Equal(t, 5, result.TotalPages)
}
