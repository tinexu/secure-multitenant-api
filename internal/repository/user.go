package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tinexu/secure-multitenant-api/internal/models"
)

var ErrUserNotFound = errors.New("user not found")
var ErrEmailAlreadyExists = errors.New("email already exists")

type UserRepository struct {
	pool *pgxpool.Pool
}

/* constructor */
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		pool: pool,
	}
}

func (repo *UserRepository) Create(ctx context.Context, email string, passwordHash string) (models.User, error) {
	query := `
		INSERT INTO users (email, password_hash)
		VALUES ($1, $2)
		RETURNING id, email, password_hash, created_at;
	`

	/* execute query that returns one row */
	row := repo.pool.QueryRow(ctx, query, email, passwordHash)

	/* initialize empty user */
	var user models.User
	var pgErr *pgconn.PgError

	/* populate fields with Scan() */
	err := row.Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
	)

	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_key" {
			return models.User{}, ErrEmailAlreadyExists
		}
	}

	if err != nil {
		return models.User{}, fmt.Errorf("models.User could not be populated: %w", err)
	}

	return user, nil
}

func (repo *UserRepository) GetByEmail(ctx context.Context, email string) (models.User, error) {
	query := `
		SELECT id, email, password_hash, created_at
		FROM users u
		WHERE u.email = $1
	`

	row := repo.pool.QueryRow(ctx, query, email)

	/* initialize empty user */
	var user models.User

	/* populate fields with Scan() */
	err := row.Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, ErrUserNotFound
	}

	/* catches other errors */
	if err != nil {
		return models.User{}, fmt.Errorf("get user by email failed: %w", err)
	}

	return user, nil
}
