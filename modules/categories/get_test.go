package categories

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

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs(int64(3), 1).
		WillReturnRows(categoryRows())

	category, err := svc.GetByID(t.Context(), 3)
	require.NoError(t, err)
	require.Equal(t, uint(3), category.ID)
	require.Equal(t, "Fiction", category.Name)
}

func TestGetByID_NotFound(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs(int64(99), 1).
		WillReturnError(gorm.ErrRecordNotFound)

	_, err := svc.GetByID(t.Context(), 99)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestGetByID_DBError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "categories" WHERE`)).
		WithArgs(int64(3), 1).
		WillReturnError(errors.New("query failed"))

	_, err := svc.GetByID(t.Context(), 3)
	require.Error(t, err)
	require.Contains(t, err.Error(), "query failed")
}
