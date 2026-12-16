package users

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

func userRows() *sqlmock.Rows {
	return userRowsWith(7, "user.a", "user.a@test.local", "Jl. Lama No. 1", "", "")
}

func userRowsWith(id int64, username, email, address, picture, pictureID string) *sqlmock.Rows {
	createdAt := time.Date(2026, time.December, 1, 10, 0, 0, 0, time.UTC)

	return sqlmock.NewRows([]string{
		"id", "username", "email", "password", "address",
		"province_id", "city_id", "district_id",
		"profile_picture", "profile_picture_id", "role",
		"created_at", "updated_at", "deleted_at",
	}).AddRow(
		id, username, email, "hashed-password", address,
		int64(1), int64(2), int64(3),
		picture, pictureID, "user",
		createdAt, createdAt, nil,
	)
}

func editProfileRequest() *EditProfileRequest {
	return &EditProfileRequest{
		Username:         "user.b",
		Email:            "user.b@test.local",
		Address:          "Jl. Baru No. 2",
		ProfilePicture:   "https://cdn.test/profile.png",
		ProfilePictureID: "profile-1",
	}
}
