package service

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
	"unicode"

	"github.com/google/uuid"
	"golang.org/x/crypto/argon2"
	"plataformaweb/backend/domain"
)

const argonMemory uint32 = 64 * 1024
const argonIterations uint32 = 3
const argonParallelism uint8 = 2

// #nosec G101 -- hash público de relleno para mantener tiempo de respuesta uniforme.
const dummyPasswordHash = "$argon2id$v=19$m=65536,t=3,p=2$AAAAAAAAAAAAAAAAAAAAAA$VxFQxe7F6QHjh7rCYqaACfY7BY5c2UxGrrKa01R7M8E"

type AuthRepository interface {
	FindAuthByUsername(context.Context, string) (*domain.UsuarioAuth, error)
	FindAuthByID(context.Context, uuid.UUID) (*domain.UsuarioAuth, error)
	UpdatePassword(context.Context, uuid.UUID, string) error
}
type AuthService struct{ users AuthRepository }

func NewAuthService(users AuthRepository) *AuthService { return &AuthService{users: users} }

func (s *AuthService) Login(ctx context.Context, username, password string) (*domain.UsuarioAuth, error) {
	u, err := s.users.FindAuthByUsername(ctx, strings.TrimSpace(username))
	if err != nil {
		return nil, err
	}
	if u == nil {
		_ = verifyPassword(dummyPasswordHash, password)
		return nil, domain.NewUnauthorizedError("Usuario o contraseña incorrectos")
	}
	passwordOK := verifyPassword(u.PasswordHash, password)
	if !u.Activo || !passwordOK {
		return nil, domain.NewUnauthorizedError("Usuario o contraseña incorrectos")
	}
	return u, nil
}
func (s *AuthService) Current(ctx context.Context, id uuid.UUID) (*domain.UsuarioAuth, error) {
	return s.users.FindAuthByID(ctx, id)
}
func (s *AuthService) ChangePassword(ctx context.Context, id uuid.UUID, password string) error {
	if err := validatePassword(password); err != nil {
		return err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	return s.users.UpdatePassword(ctx, id, hash)
}
func validatePassword(password string) error {
	if len([]rune(password)) < 8 || len([]rune(password)) > 128 {
		return domain.NewBadRequestError("La contraseña debe tener entre 8 y 128 caracteres", nil)
	}
	var upper, digit, special bool
	for _, character := range password {
		switch {
		case unicode.IsUpper(character):
			upper = true
		case unicode.IsDigit(character):
			digit = true
		case unicode.IsPunct(character) || unicode.IsSymbol(character):
			special = true
		}
	}
	if !upper || !digit || !special {
		return domain.NewBadRequestError("La contraseña debe incluir una mayúscula, un número y un carácter especial", nil)
	}
	common := map[string]struct{}{"password": {}, "password123": {}, "123456789": {}, "qwertyuiop": {}, "adminadmin": {}, "cambiarestateclave": {}}
	if _, found := common[strings.ToLower(strings.ReplaceAll(password, " ", ""))]; found {
		return domain.NewBadRequestError("La contraseña es demasiado común", nil)
	}
	return nil
}
func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(password), salt, argonIterations, argonMemory, argonParallelism, 32)
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s", argonMemory, argonIterations, argonParallelism, base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(hash)), nil
}
func verifyPassword(encoded, password string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" {
		return false
	}
	var memory, iterations uint32
	var parallelism uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism); err != nil || memory == 0 || memory > 128*1024 || iterations == 0 || iterations > 10 || parallelism == 0 || parallelism > 8 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expected) != 32 {
		return false
	}
	actual := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, 32)
	return subtle.ConstantTimeCompare(actual, expected) == 1
}
