package rents

import (
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestDelete_ReturnedSuccess(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	expectRentGetByID(mock, "returned")
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "rents" SET "deleted_at"`)).
		WithArgs(sqlmock.AnyArg(), int64(21)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := svc.Delete(t.Context(), 21)
	require.NoError(t, err)
}

func TestDelete_CancelledSuccess(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	expectRentGetByID(mock, "cancelled")
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "rents" SET "deleted_at"`)).
		WithArgs(sqlmock.AnyArg(), int64(21)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := svc.Delete(t.Context(), 21)
	require.NoError(t, err)
}

func TestDelete_PendingRejected(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	expectRentGetByID(mock, "pending")

	err := svc.Delete(t.Context(), 21)
	require.Error(t, err)
	require.Contains(t, err.Error(), "must be returned or cancelled")
}

func TestDelete_NotFound(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "rents" WHERE`)).
		WithArgs(int64(99), 1).
		WillReturnError(gorm.ErrRecordNotFound)

	err := svc.Delete(t.Context(), 99)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestDelete_DeleteError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	expectRentGetByID(mock, "returned")
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "rents" SET "deleted_at"`)).
		WillReturnError(errors.New("delete failed"))

	err := svc.Delete(t.Context(), 21)
	require.Error(t, err)
	require.Contains(t, err.Error(), "delete failed")
}

// Delete does not inspect RowsAffected, so a no-op soft delete still returns nil.
func TestDelete_RowsAffectedZeroReturnsNil(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	expectRentGetByID(mock, "returned")
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "rents" SET "deleted_at"`)).
		WillReturnResult(sqlmock.NewResult(0, 0))

	err := svc.Delete(t.Context(), 21)
	require.NoError(t, err)
}
