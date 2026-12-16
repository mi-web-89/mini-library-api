package books

import (
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestUpdate_Success(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)
	req := bookRequest()

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "books" SET`)).
		WithArgs(
			req.Title, req.Description, req.Publisher, int64(req.Year), int64(req.Stock),
			req.ImageLink, req.ImageID, int64(req.CategoryID),
			sqlmock.AnyArg(), int64(11),
		).
		WillReturnResult(sqlmock.NewResult(0, 1))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WithArgs(int64(11), 1).
		WillReturnRows(bookRowsWith(11, req.Title, req.Stock))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs(int64(3)).
		WillReturnRows(categoryRows())

	book, err := svc.Update(t.Context(), 11, req)
	require.NoError(t, err)
	require.Equal(t, uint(11), book.ID)
	require.Equal(t, req.Title, book.Title)
	require.Equal(t, req.Stock, book.Stock)
}

func TestUpdate_UpdateError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "books" SET`)).
		WillReturnError(errors.New("update failed"))

	_, err := svc.Update(t.Context(), 11, bookRequest())
	require.Error(t, err)
	require.Contains(t, err.Error(), "update failed")
}

func TestUpdate_GetAfterUpdateError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "books" SET`)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WithArgs(int64(11), 1).
		WillReturnError(gorm.ErrRecordNotFound)

	_, err := svc.Update(t.Context(), 11, bookRequest())
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

// BUG-06: Updates(&struct) skips the zero value, so stock cannot be set to 0.
func TestUpdate_StockToZero(t *testing.T) {
	t.Skip("BUG-06: GORM Updates skips stock=0")
}
