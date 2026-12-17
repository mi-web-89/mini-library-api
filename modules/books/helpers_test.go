package books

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
	createdAt := time.Date(2026, time.December, 1, 10, 0, 0, 0, time.UTC)

	return sqlmock.NewRows([]string{
		"id", "name", "description", "created_at", "updated_at", "deleted_at",
	}).AddRow(int64(3), "Fiction", "Buku fiksi", createdAt, createdAt, nil)
}

func bookRows() *sqlmock.Rows {
	return bookRowsWith(11, "Go in Action", 5)
}

func bookRowsWith(id int64, title string, stock uint) *sqlmock.Rows {
	createdAt := time.Date(2026, time.December, 1, 10, 0, 0, 0, time.UTC)

	return sqlmock.NewRows([]string{
		"id", "title", "description", "publisher", "year", "stock",
		"image_link", "image_id", "category_id", "created_at", "updated_at", "deleted_at",
	}).AddRow(
		id, title, "Buku tentang Go", "Manning", int64(2024), int64(stock),
		"https://cdn.test/go.png", "image-1", int64(3), createdAt, createdAt, nil,
	)
}

func bookRequest() *BookRequest {
	return &BookRequest{
		Title:       "Go in Practice",
		Description: "Buku latihan Go",
		Publisher:   "Manning",
		Year:        2025,
		Stock:       4,
		CategoryID:  3,
		ImageLink:   "https://cdn.test/go-practice.png",
		ImageID:     "image-2",
	}
}
