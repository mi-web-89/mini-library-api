package users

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
	req := editProfileRequest()

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "users" SET`)).
		WithArgs(
			req.Username, req.Email, req.Address,
			req.ProfilePicture, req.ProfilePictureID,
			sqlmock.AnyArg(),
			int64(7),
		).
		WillReturnResult(sqlmock.NewResult(0, 1))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE`)).
		WithArgs(int64(7), 1).
		WillReturnRows(userRowsWith(7, req.Username, req.Email, req.Address, req.ProfilePicture, req.ProfilePictureID))

	user, err := svc.Update(t.Context(), req, 7)
	require.NoError(t, err)
	require.Equal(t, req.Username, user.Username)
	require.Equal(t, req.Email, user.Email)
	require.Equal(t, req.Address, user.Address)
	require.Equal(t, req.ProfilePicture, user.ProfilePicture)
}

func TestUpdate_UpdateError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "users" SET`)).
		WillReturnError(errors.New("update failed"))

	_, err := svc.Update(t.Context(), editProfileRequest(), 7)
	require.Error(t, err)
	require.Contains(t, err.Error(), "update failed")
}

func TestUpdate_GetAfterUpdateError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "users" SET`)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE`)).
		WithArgs(int64(7), 1).
		WillReturnError(gorm.ErrRecordNotFound)

	_, err := svc.Update(t.Context(), editProfileRequest(), 7)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestUpdate_DuplicateEmail(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "users" SET`)).
		WillReturnError(gorm.ErrDuplicatedKey)

	_, err := svc.Update(t.Context(), editProfileRequest(), 7)
	require.Error(t, err)
	require.ErrorIs(t, err, gorm.ErrDuplicatedKey)
}
