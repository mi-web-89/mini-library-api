package utils

import (
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type paginationTestItem struct {
	ID   uint
	Name string
}

func (paginationTestItem) TableName() string {
	return "items"
}

func setupPaginationMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	t.Cleanup(func() {
		assert.NoError(t, mock.ExpectationsWereMet())
		_ = sqlDB.Close()
	})

	gormDB, err := gorm.Open(
		postgres.New(postgres.Config{Conn: sqlDB}),
		&gorm.Config{
			SkipDefaultTransaction: true,
			Logger:                 logger.Default.LogMode(logger.Silent),
		},
	)
	require.NoError(t, err)

	return gormDB, mock
}

func TestPagination_DefaultsAndBounds(t *testing.T) {
	pagination := Pagination{}

	require.Equal(t, DefaultPage, pagination.GetPage())
	require.Equal(t, DefaultLimit, pagination.GetLimit())
	require.Equal(t, 0, pagination.GetOffset())

	pagination = Pagination{Page: -5, Limit: -10}
	require.Equal(t, DefaultPage, pagination.GetPage())
	require.Equal(t, DefaultLimit, pagination.GetLimit())
	require.Equal(t, 0, pagination.GetOffset())

	pagination = Pagination{Page: 2, Limit: 500}
	require.Equal(t, MaxLimit, pagination.GetLimit())
	require.Equal(t, MaxLimit, pagination.GetOffset())

	pagination = Pagination{Page: 3, Limit: 5}
	require.Equal(t, 10, pagination.GetOffset())
}

func TestPagination_GetSort(t *testing.T) {
	pagination := Pagination{}
	require.Equal(t, DefaultSort, pagination.GetSort())

	pagination = Pagination{Sort: "  name   DESC "}
	require.Equal(t, "name desc", pagination.GetSort())

	pagination = Pagination{Sort: "name; DROP TABLE users"}
	require.Equal(t, DefaultSort, pagination.GetSort())

	pagination = Pagination{Sort: "name sideway"}
	require.Equal(t, DefaultSort, pagination.GetSort())
}

func TestParsePagination(t *testing.T) {
	pagination, err := ParsePagination("2", "500", "name desc", "fic", "name")
	require.NoError(t, err)
	require.Equal(t, 2, pagination.Page)
	require.Equal(t, MaxLimit, pagination.Limit)
	require.Equal(t, "name desc", pagination.Sort)
	require.Equal(t, "fic", pagination.Search)
	require.Equal(t, "name", pagination.Keyword)

	pagination, err = ParsePagination("", "", "", "fic", "name")
	require.NoError(t, err)
	require.Equal(t, DefaultPage, pagination.Page)
	require.Equal(t, DefaultLimit, pagination.Limit)

	_, err = ParsePagination("-1", "10", "", "", "name")
	require.ErrorIs(t, err, ErrInvalidPage)

	_, err = ParsePagination("1", "-1", "", "", "name")
	require.ErrorIs(t, err, ErrInvalidLimit)

	_, err = ParsePagination("abc", "10", "", "", "name")
	require.ErrorIs(t, err, ErrInvalidPage)

	_, err = ParsePagination("1", "abc", "", "", "name")
	require.ErrorIs(t, err, ErrInvalidLimit)

	_, err = ParsePagination("1", "10", "id; drop table users", "", "name")
	require.ErrorIs(t, err, ErrInvalidSort)
}

func TestPaginate_CountRespectsSearchAndLimitsRows(t *testing.T) {
	gormDB, mock := setupPaginationMockDB(t)
	items := []paginationTestItem{}
	pagination := Pagination{Page: 1, Limit: 1000, Sort: "name desc", Search: "Go", Keyword: "name"}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "items" WHERE "name" LIKE $1`)).
		WithArgs("Go%").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(2)))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "items" WHERE "name" LIKE $1 ORDER BY "name" DESC LIMIT $2`)).
		WithArgs("Go%", MaxLimit).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).
			AddRow(int64(1), "Go in Action").
			AddRow(int64(2), "Go in Practice"))

	err := gormDB.Scopes(Paginate(&items, &pagination, gormDB)).Find(&items).Error
	require.NoError(t, err)
	require.Equal(t, int64(2), pagination.TotalRows)
	require.Equal(t, 1, pagination.TotalPages)
	require.Len(t, items, 2)
}

func TestPaginate_CountErrorIsReturned(t *testing.T) {
	gormDB, mock := setupPaginationMockDB(t)
	items := []paginationTestItem{}
	pagination := Pagination{Page: 1, Limit: 10, Search: "Go", Keyword: "name"}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "items" WHERE "name" LIKE $1`)).
		WithArgs("Go%").
		WillReturnError(errors.New("count failed"))

	err := gormDB.Scopes(Paginate(&items, &pagination, gormDB)).Find(&items).Error
	require.Error(t, err)
	require.Contains(t, err.Error(), "count failed")
	require.Equal(t, int64(0), pagination.TotalRows)
}

func TestPaginate_RejectsUnsafeSortAndKeyword(t *testing.T) {
	gormDB, _ := setupPaginationMockDB(t)

	items := []paginationTestItem{}
	pagination := Pagination{Page: 1, Limit: 10, Sort: "id; drop table items", Keyword: "name"}
	err := gormDB.Scopes(Paginate(&items, &pagination, gormDB)).Find(&items).Error
	require.ErrorIs(t, err, ErrInvalidSort)

	pagination = Pagination{Page: 1, Limit: 10, Search: "Go", Keyword: "name; drop table items"}
	err = gormDB.Scopes(Paginate(&items, &pagination, gormDB)).Find(&items).Error
	require.ErrorIs(t, err, ErrInvalidSearchColumn)

	pagination = Pagination{Page: 1, Limit: 10, Sort: "kolom_tidak_ada"}
	err = gormDB.Scopes(Paginate(&items, &pagination, gormDB)).Find(&items).Error
	require.ErrorIs(t, err, ErrInvalidSort)
}
