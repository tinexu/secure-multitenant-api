package auth

import (
    "context"
    "time"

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