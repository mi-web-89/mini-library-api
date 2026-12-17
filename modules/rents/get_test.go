package rents

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestGetByID_Success(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "rents" WHERE`)).
		WithArgs(int64(21), 1).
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

	rent, err := svc.GetByID(t.Context(), 21)
	require.NoError(t, err)
	require.Equal(t, uint(21), rent.ID)
	require.Equal(t, uint(7), rent.UserID)
	require.Equal(t, uint(11), rent.BookID)
	require.Equal(t, "user.a", rent.User.Username)
	require.Equal(t, "Go in Action", rent.Book.Title)
	require.Equal(t, "Fiction", rent.Book.Category.Name)
}

func TestGetByID_NotFound(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "rents" WHERE`)).
		WithArgs(int64(99), 1).
		WillReturnError(gorm.ErrRecordNotFound)

	_, err := svc.GetByID(t.Context(), 99)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}
