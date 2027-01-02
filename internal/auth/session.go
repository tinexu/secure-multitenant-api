package auth

import (
    "context"
    "time"
	"fmt"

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

/* issue a session */
func (s *SessionService) Issue(ctx context.Context, userID string,) (string, time.Time, error) {
	token, err := GenerateToken()
	if err != nil {
		return "", time.Time{}, err
	}

	hash := HashToken(token)
	expiresAt := time.Now().UTC().Add(sessionLifetime)

	session, err := s.sessions.Create(ctx, userID, hash, expiresAt)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("creation failed: %w", err)
	}

	return token, session.ExpiresAt, nil
}