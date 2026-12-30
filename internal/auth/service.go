package auth

import (
    "context"
    "time"
	"strings"
	"net/mail"
	"fmt"
	"unicode/utf8"

    "github.com/tinexu/secure-multitenant-api/internal/models"
)

type UserStore interface {
    Create(ctx context.Context, email string, passwordHash string) (models.User, error)
    GetByEmail(ctx context.Context, email string) (models.User, error)
}

type AuthService struct {
    users UserStore
}

type PublicUser struct {
    ID        string    `json:"id"`
    Email     string    `json:"email"`
    CreatedAt time.Time `json:"created_at"`
}

/* constructor */
func NewAuthService(users UserStore) *AuthService {
	return &AuthService{
		users: users,
	}
}

func (s *AuthService) Register(ctx context.Context, email string, password string) (PublicUser, error) {
	cleanEmail := strings.TrimSpace(email)

	cleanEmailLower := strings.ToLower(cleanEmail)

	if cleanEmailLower == "" {
		return PublicUser{}, fmt.Errorf("Invalid email")
	}

	addr, err := mail.ParseAddress(cleanEmailLower)
	if err != nil {
		return PublicUser{}, fmt.Errorf("Invalid email")
	}

	if addr.Address != cleanEmailLower {
		return PublicUser{}, fmt.Errorf("Mismatched address")
	}

	passwordLength := utf8.RuneCountInString(password)

	if passwordLength < 15 || passwordLength > 128 {
		return PublicUser{}, fmt.Errorf("Invalid password")
	}
}