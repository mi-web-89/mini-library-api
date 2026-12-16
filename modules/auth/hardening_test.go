package auth

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func TestRegister_PasswordTooLong(t *testing.T) {
	gormDB, _ := setupMockDB(t)
	r := register{repository: gormDB}
	req := testRegisterReq()
	req.Password = strings.Repeat("A", 73) + "1a!"

	_, err := r.Register(t.Context(), req)
	require.ErrorIs(t, err, bcrypt.ErrPasswordTooLong)
}

func TestRegister_DuplicateKey(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	r := register{repository: gormDB}

	expectRegisterInsert(mock).
		WillReturnError(gorm.ErrDuplicatedKey)

	_, err := r.Register(t.Context(), testRegisterReq())
	require.ErrorIs(t, err, gorm.ErrDuplicatedKey)
}

func TestLogin_RecordNotFound(t *testing.T) {
	gormDB, mock := setupMockDB(t)
	l := login{repository: gormDB}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE email =`)).
		WithArgs("test@example.com", 1).
		WillReturnError(gorm.ErrRecordNotFound)

	_, err := l.Login(t.Context(), testLoginReq())
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

// BUG-15: handler validation does not reject passwords longer than 72 bytes;
// the service only fails later in bcrypt. The service test above documents the
// current failure mode until handler validation is fixed.
func TestRegister_PasswordTooLongReturnsValidationError(t *testing.T) {
	t.Skip("BUG-15: password length is validated by bcrypt, not by the handler")
}

func TestNew_WiresService(t *testing.T) {
	gormDB, _ := setupMockDB(t)

	svc := New(gormDB)
	require.NotNil(t, svc)
}
