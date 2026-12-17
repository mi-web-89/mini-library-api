package categories

import (
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	t.Cleanup(func() {
		assert.NoError(t, mock.ExpectationsWereMet())
		_ = sqlDB.Close()
	})

	gormDB, err := gorm.Open(
		postgres.New(postgres.Config{Conn: sqlDB}),
		&gorm.Config{
			SkipDefaultTransaction: true,
			Logger:                 logger.Default.LogMode(logger.Silent),
		},
	)
	require.NoError(t, err)

	return gormDB, mock
}

func categoryRows() *sqlmock.Rows {
	return categoryRowsWith(3, "Fiction")
}

func categoryRowsWith(id int64, name string) *sqlmock.Rows {
	createdAt := time.Date(2026, time.December, 1, 10, 0, 0, 0, time.UTC)

	return sqlmock.NewRows([]string{
		"id", "name", "description", "created_at", "updated_at", "deleted_at",
	}).AddRow(
		id, name, "Buku fiksi", createdAt, createdAt, nil,
	)
}

func categoryRequest() *CategoryRequest {
	return &CategoryRequest{
		Name:        "History",
		Description: "Buku sejarah",
	}
}
