package users

import (
	"errors"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestGetProfile_Success(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE`)).
		WithArgs(int64(7), 1).
		WillReturnRows(userRows())

	user, err := svc.GetProfile(t.Context(), 7)
	require.NoError(t, err)
	require.Equal(t, uint(7), user.ID)
	require.Equal(t, "user.a", user.Username)
	require.Equal(t, "user.a@test.local", user.Email)
	require.Equal(t, "user", user.Role)
}

func TestGetProfile_NotFound(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE`)).
		WithArgs(int64(99), 1).
		WillReturnError(gorm.ErrRecordNotFound)

	_, err := svc.GetProfile(t.Context(), 99)
	require.Error(t, err)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestGetProfile_DBError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE`)).
		WithArgs(int64(7), 1).
		WillReturnError(errors.New("connection reset"))

	_, err := svc.GetProfile(t.Context(), 7)
	require.Error(t, err)
	require.Contains(t, err.Error(), "connection reset")
}
