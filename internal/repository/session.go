package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tinexu/secure-multitenant-api/internal/models"
)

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