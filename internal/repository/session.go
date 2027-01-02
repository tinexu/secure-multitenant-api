package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tinexu/secure-multitenant-api/internal/models"
)

/* sentinel errors */
var ErrSessionNotFound = errors.New("session not found")
var ErrInvalidSession = errors.New("invalid session")

type SessionRepository struct {
    pool *pgxpool.Pool
}

/* constructor */
func NewSessionRepository(pool *pgxpool.Pool) *SessionRepository {
	return &SessionRepository{
		pool: pool,
	}
}

func (repo *SessionRepository) Create(ctx context.Context, userID string, tokenHash string, expiresAt time.Time,) (models.Session, error) {
	query := `
		INSERT INTO sessions (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, token_hash, created_at, expires_at, revoked_at;
	`

	/* execute query that returns one row */
	row := repo.pool.QueryRow(ctx, query, userID, tokenHash, expiresAt)

	var session models.Session

	/* populate all fields */
	err := row.Scan(
		&session.ID,
		&session.UserID,
		&session.TokenHash,
		&session.CreatedAt,
		&session.ExpiresAt,
		&session.RevokedAt,
	)

	if err != nil {
		return models.Session{}, fmt.Errorf("models.Session could not be populated: %w", err)
	}

	return session, nil
}

func (repo *SessionRepository) GetActiveByTokenHash(ctx context.Context,tokenHash string,) (models.Session, error) {
	query := `
		SELECT id, user_id, token_hash, created_at, expires_at, revoked_at
		FROM sessions
		WHERE token_hash = $1
		AND expires_at > NOW()
		AND revoked_at IS NULL;
	`

	/* execute query that returns one row */
	row := repo.pool.QueryRow(ctx, query, tokenHash)

	var session models.Session

	/* populate all fields */
	err := row.Scan(
		&session.ID,
		&session.UserID,
		&session.TokenHash,
		&session.CreatedAt,
		&session.ExpiresAt,
		&session.RevokedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return models.Session{}, ErrSessionNotFound
	}

	/* return any other errors */
	if err != nil {
		return models.Session{}, fmt.Errorf("models.Session could not be populated: %w", err)
	}

	return session, nil
}

/* power logout endpoint */
func (repo *SessionRepository) Revoke(ctx context.Context,tokenHash string,) error {
	query := `
		UPDATE sessions
		SET revoked_at = NOW()
		WHERE token_hash = $1
		AND revoked_at IS NULL;
	`

	_, err := repo.pool.Exec(ctx, query, tokenHash)
	if err != nil {
		return fmt.Errorf("session revocation failed: %w", err)
	}

	return nil
}

func (repo *SessionRepository) RevokeAllByUserID(ctx context.Context, userID string,) error {
	query := `
		UPDATE sessions
		SET revoked_at = NOW()
		WHERE user_id = $1
		AND revoked_at IS NULL;
	`

	_, err := repo.pool.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("session revocation failed: %w", err)
	}

	return nil
}