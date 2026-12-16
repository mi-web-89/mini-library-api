package books

import (
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestCreate_Success(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)
	req := bookRequest()

	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "books"`)).
		WithArgs(
			req.Title, req.Description, req.Publisher, int64(req.Year), int64(req.Stock),
			req.ImageLink, req.ImageID, int64(req.CategoryID),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
		).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(11)))

	mock.ExpectQuery(regexp.QuoteMeta(`FROM "books" WHERE`)).
		WithArgs(1).
		WillReturnRows(bookRows())

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs(int64(3)).
		WillReturnRows(categoryRows())

	book, err := svc.Create(t.Context(), req)
	require.NoError(t, err)
	require.Equal(t, uint(11), book.ID)
	require.Equal(t, "Go in Action", book.Title)
	require.Equal(t, "Fiction", book.Category.Name)
}

func TestCreate_InsertError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "books"`)).
		WillReturnError(errors.New("insert failed"))

	_, err := svc.Create(t.Context(), bookRequest())
	require.Error(t, err)
	require.Contains(t, err.Error(), "insert failed")
}

func TestCreate_LastError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "books"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(11)))

	mock.ExpectQuery(regexp.QuoteMeta(`FROM "books" WHERE`)).
		WithArgs(1).
		WillReturnError(errors.New("last failed"))

	_, err := svc.Create(t.Context(), bookRequest())
	require.Error(t, err)
	require.Contains(t, err.Error(), "last failed")
}

func TestCreate_PreloadError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "books"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(11)))

	mock.ExpectQuery(regexp.QuoteMeta(`FROM "books" WHERE`)).
		WithArgs(1).
		WillReturnRows(bookRows())

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs(int64(3)).
		WillReturnError(errors.New("preload failed"))

	_, err := svc.Create(t.Context(), bookRequest())
	require.Error(t, err)
	require.Contains(t, err.Error(), "preload failed")
}

// BUG-07: Create followed by Last can return an unrelated concurrent row.
func TestCreate_ConcurrentInsertReturnsWrongRow(t *testing.T) {
	t.Skip("BUG-07: Last() after Create can return another concurrent row")
}
