package auth

import (
    "context"
    "time"
	"fmt"
	"errors"
	"encoding/hex"

	"github.com/tinexu/secure-multitenant-api/internal/repository"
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

func (s *SessionService) Validate(ctx context.Context, token string,) (string, error) {
	if len(token) != tokenLength * 2 {
		return "", ErrInvalidSession
	}

	_, err := hex.DecodeString(token)
	if err != nil {
		return "", ErrInvalidSession
	}

	hash := HashToken(token)

	session, err := s.sessions.GetActiveByTokenHash(ctx, hash)
	if errors.Is(err, repository.ErrSessionNotFound) {
		return "", ErrInvalidSession
	}
	
	if err != nil {
		return "", fmt.Errorf("session lookup failed: %w", err)
	}

	return session.UserID, nil
}

func (s *SessionService) Revoke(ctx context.Context, token string,) error {
	if len(token) != tokenLength * 2 {
		return ErrInvalidSession
	}

	_, err := hex.DecodeString(token)
	if err != nil {
		return ErrInvalidSession
	}

	hash := HashToken(token)

	err = s.sessions.Revoke(ctx, hash)
	if err != nil {
		return fmt.Errorf("session revocation failed: %w", err)
	}

	return nil
}

func (s *SessionService) RevokeAll(ctx context.Context,userID string,) error {
	if userID == "" {
		return ErrInvalidSession
	}

	err := s.sessions.RevokeAllByUserID(ctx, userID)
	if err != nil {
		return fmt.Errorf("session revocations failed: %w", err)
	}

	return nil
}