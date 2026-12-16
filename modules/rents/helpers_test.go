package rents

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

func userRows() *sqlmock.Rows {
	createdAt := time.Date(2026, time.December, 1, 10, 0, 0, 0, time.UTC)

	return sqlmock.NewRows([]string{
		"id", "username", "email", "password", "address",
		"province_id", "city_id", "district_id",
		"profile_picture", "profile_picture_id", "role",
		"created_at", "updated_at", "deleted_at",
	}).AddRow(
		int64(7), "user.a", "user.a@test.local", "hashed", "Jl. Test",
		int64(1), int64(2), int64(3), "", "", "user",
		createdAt, createdAt, nil,
	)
}

func bookRows() *sqlmock.Rows {
	return bookRowsWithStock(11, 2)
}

func bookRowsWithStock(id int64, stock uint) *sqlmock.Rows {
	createdAt := time.Date(2026, time.December, 1, 10, 0, 0, 0, time.UTC)

	return sqlmock.NewRows([]string{
		"id", "title", "description", "publisher", "year", "stock",
		"image_link", "image_id", "category_id", "created_at", "updated_at", "deleted_at",
	}).AddRow(
		id, "Go in Action", "Buku tentang Go", "Manning", int64(2024), int64(stock),
		"https://cdn.test/go.png", "image-1", int64(3), createdAt, createdAt, nil,
	)
}

func rentRows() *sqlmock.Rows {
	return rentRowsWith(21, 7, 11, "pending")
}

func rentRowsWith(id, userID, bookID int64, status string) *sqlmock.Rows {
	createdAt := time.Date(2026, time.December, 1, 10, 0, 0, 0, time.UTC)
	returnTime := createdAt.AddDate(0, 0, 7)

	return sqlmock.NewRows([]string{
		"id", "user_id", "book_id", "fee", "courier", "duration", "status",
		"return_time", "returned_at", "created_at", "updated_at", "deleted_at",
	}).AddRow(
		id, userID, bookID, 15000.0, "jne", int64(7), status,
		returnTime, nil, createdAt, createdAt, nil,
	)
}

func rentRequest() *RentRequest {
	return &RentRequest{
		Books:      []uint{11},
		Duration:   7,
		Courier:    "jne",
		UserId:     7,
		Fee:        15000,
		ReturnTime: time.Date(2026, time.December, 8, 10, 0, 0, 0, time.UTC),
	}
}
