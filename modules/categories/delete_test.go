package categories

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

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs(int64(3), 1).
		WillReturnRows(categoryRows())

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "categories" SET "deleted_at"`)).
		WithArgs(sqlmock.AnyArg(), int64(3)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := svc.Delete(t.Context(), 3)
	require.NoError(t, err)
}

func TestDelete_NotFound(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs(int64(99), 1).
		WillReturnError(gorm.ErrRecordNotFound)

	err := svc.Delete(t.Context(), 99)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestDelete_DeleteError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs(int64(3), 1).
		WillReturnRows(categoryRows())

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "categories" SET "deleted_at"`)).
		WillReturnError(errors.New("delete failed"))

	err := svc.Delete(t.Context(), 3)
	require.Error(t, err)
	require.Contains(t, err.Error(), "delete failed")
}

// Delete does not check RowsAffected, so a no-op soft delete still returns nil.
// Kept as a characterization test until the behavior is fixed.
func TestDelete_RowsAffectedZeroReturnsNil(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs(int64(3), 1).
		WillReturnRows(categoryRows())

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "categories" SET "deleted_at"`)).
		WillReturnResult(sqlmock.NewResult(0, 0))

	err := svc.Delete(t.Context(), 3)
	require.NoError(t, err)
}
