package categories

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
	req := categoryRequest()

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "categories" SET`)).
		WithArgs(req.Name, req.Description, sqlmock.AnyArg(), int64(3)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs(int64(3), 1).
		WillReturnRows(categoryRowsWith(3, req.Name))

	category, err := svc.Update(t.Context(), 3, req)
	require.NoError(t, err)
	require.Equal(t, uint(3), category.ID)
	require.Equal(t, req.Name, category.Name)
}

func TestUpdate_UpdateError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "categories" SET`)).
		WillReturnError(errors.New("update failed"))

	_, err := svc.Update(t.Context(), 3, categoryRequest())
	require.Error(t, err)
	require.Contains(t, err.Error(), "update failed")
}

func TestUpdate_GetAfterUpdateError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "categories" SET`)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs(int64(3), 1).
		WillReturnError(gorm.ErrRecordNotFound)

	_, err := svc.Update(t.Context(), 3, categoryRequest())
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestUpdate_DuplicateName(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "categories" SET`)).
		WillReturnError(gorm.ErrDuplicatedKey)

	_, err := svc.Update(t.Context(), 3, categoryRequest())
	require.ErrorIs(t, err, gorm.ErrDuplicatedKey)
}
