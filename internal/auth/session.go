package auth

import (
    "context"
    "time"

    "github.com/tinexu/secure-multitenant-api/internal/models"
)

const sessionLifetime = 8 * time.Hour

type SessionStore interface {
    Create(ctx context.Context, userID string, tokenHash string, expiresAt time.Time) (models.Session, error)
    GetActiveByTokenHash(ctx context.Context, tokenHash string) (models.Session, error)
    Revoke(ctx context.Context, tokenHash string) error
    RevokeAllByUserID(ctx context.Context, userID string) error
}

type SessionService struct {
    sessions SessionStore
}

func NewSessionService(sessions SessionStore) *SessionService {
	return &SessionService{
		sessions: sessions,
	}
}