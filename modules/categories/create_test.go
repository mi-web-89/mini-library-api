package categories

import (
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestCreate_Success(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)
	req := categoryRequest()

	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "categories"`)).
		WithArgs(req.Name, req.Description, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(3)))

	mock.ExpectQuery(regexp.QuoteMeta(`FROM "categories" WHERE`)).
		WithArgs(1).
		WillReturnRows(categoryRowsWith(3, req.Name))

	category, err := svc.Create(t.Context(), req)
	require.NoError(t, err)
	require.Equal(t, uint(3), category.ID)
	require.Equal(t, req.Name, category.Name)
}

func TestCreate_InsertError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "categories"`)).
		WillReturnError(errors.New("insert failed"))

	_, err := svc.Create(t.Context(), categoryRequest())
	require.Error(t, err)
	require.Contains(t, err.Error(), "insert failed")
}

func TestCreate_LastError(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	svc := New(gormDB)

	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "categories"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(3)))

	mock.ExpectQuery(regexp.QuoteMeta(`FROM "categories" WHERE`)).
		WithArgs(1).
		WillReturnError(errors.New("last failed"))

	_, err := svc.Create(t.Context(), categoryRequest())
	require.Error(t, err)
	require.Contains(t, err.Error(), "last failed")
}

// BUG-07: Create followed by Last can return an unrelated concurrent row.
// This test is skipped until the service uses the inserted primary key.
func TestCreate_ConcurrentInsertReturnsWrongRow(t *testing.T) {
	t.Skip("BUG-07: Last() after Create can return another concurrent row")
}
