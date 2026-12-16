package books

import (
	"errors"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestGetByID_Success(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WithArgs(int64(11), 1).
		WillReturnRows(bookRows())

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs(int64(3)).
		WillReturnRows(categoryRows())

	book, err := svc.GetByID(t.Context(), 11)
	require.NoError(t, err)
	require.Equal(t, uint(11), book.ID)
	require.Equal(t, "Go in Action", book.Title)
	require.Equal(t, uint(3), book.CategoryID)
	require.Equal(t, uint(3), book.Category.ID)
}

func TestGetByID_NotFound(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WithArgs(int64(99), 1).
		WillReturnError(gorm.ErrRecordNotFound)

	_, err := svc.GetByID(t.Context(), 99)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestGetByID_PreloadError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "books" WHERE`)).
		WithArgs(int64(11), 1).
		WillReturnRows(bookRows())

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs(int64(3)).
		WillReturnError(errors.New("preload failed"))

	_, err := svc.GetByID(t.Context(), 11)
	require.Error(t, err)
	require.Contains(t, err.Error(), "preload failed")
}
