package books

import (
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestDelete_Success(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WithArgs(int64(11), 1).
		WillReturnRows(bookRows())

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs(int64(3)).
		WillReturnRows(categoryRows())

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "books" SET "deleted_at"`)).
		WithArgs(sqlmock.AnyArg(), int64(11)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := svc.Delete(t.Context(), 11)
	require.NoError(t, err)
}

func TestDelete_NotFound(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WithArgs(int64(99), 1).
		WillReturnError(gorm.ErrRecordNotFound)

	err := svc.Delete(t.Context(), 99)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestDelete_DeleteError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WithArgs(int64(11), 1).
		WillReturnRows(bookRows())

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs(int64(3)).
		WillReturnRows(categoryRows())

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "books" SET "deleted_at"`)).
		WillReturnError(errors.New("delete failed"))

	err := svc.Delete(t.Context(), 11)
	require.Error(t, err)
	require.Contains(t, err.Error(), "delete failed")
}

// BUG-16: books can be deleted while active rents still reference them.
func TestDelete_WithActiveRent(t *testing.T) {
	t.Skip("BUG-16: active rent check is not implemented")
}
