package repository

import (
    "context"
	"errors"
	"fmt"
    "os"
    "testing"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/tinexu/secure-multitenant-api/internal/database"
)

/* helper to not repeat database initialization in every test */
func setupTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	testDatabaseURL := os.Getenv("TEST_DATABASE_URL")

	/* skip test if variable is missing */
	if testDatabaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not configured")
	}

	/* five-second timeout context */
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	/* initialize database pool */
	pool, err := database.NewPool(ctx, testDatabaseURL)

	/* cancel startup context */
	defer cancel()

	if err != nil {
		t.Fatalf("Database initialization failed")
	}

	/* register pool for cleanup */
	t.Cleanup(func() {
		pool.Close()
	})

	return pool
}

/* test user creation */
func TestUserRepositoryCreate(t *testing.T) {
	/* initialize the database */
	pool := setupTestDB(t)

	/* initialize the repository */
	repo := NewUserRepository(pool)

	/* five-second timeout context */
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	/* generate unique test email */
	email := fmt.Sprintf(
		"test-%d@example.com",
		time.Now().UnixNano(),
	)
	passwordHash := "test-password-hash"

	user, err := repo.Create(ctx, email, passwordHash)

	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(
			context.Background(), 5*time.Second,
		)
		defer cancel()
	
		_, err := pool.Exec(ctx,
			"DELETE FROM users WHERE id = $1", user.ID)
	
		if err != nil {
			t.Errorf("Cleanup failed: %v", err)
		}
	})

	if user.ID == "" {
		t.Errorf("User ID is invalid")
	}

	if user.Email != email {
		t.Errorf("Expected %v, got %v", email, user.Email)
	}

	if user.PasswordHash != passwordHash {
		t.Errorf("Expected %v, got %v", passwordHash, user.PasswordHash)
	}

	if user.CreatedAt.IsZero() {
		t.Errorf("Created at time is zero")
	}
}

func TestUserRepositoryCreateDuplicateEmail(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewUserRepository(pool)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	email := fmt.Sprintf(
		"test-%d@example.com",
		time.Now().UnixNano(),
	)
	passwordHash := "test-password-hash"

	/* create original user */
	user1, err := repo.Create(ctx, email, passwordHash)

	if err != nil {
		t.Fatalf("Initial user creation failed: %v", err)
	}

	/* register cleanup */
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(
			context.Background(), 5*time.Second,
		)
		defer cancel()

		_, err := pool.Exec(ctx,
			"DELETE FROM users WHERE id = $1", user1.ID)

		if err != nil {
			t.Errorf("Cleanup failed: %v", err)
		}
	})

	/* attempt duplicate insertion */
	_, err = repo.Create(ctx, email, passwordHash)

	if !errors.Is(err, ErrEmailAlreadyExists) {
		t.Errorf("Expected %v, got %v", ErrEmailAlreadyExists, err)
	}
}

func TestUserRepositoryGetByEmail(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewUserRepository(pool)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	email := fmt.Sprintf(
		"test-%d@example.com",
		time.Now().UnixNano(),
	)
	passwordHash := "test-password-hash"

	/* create original user */
	user, err := repo.Create(ctx, email, passwordHash)

	if err != nil {
		t.Fatalf("User creation failed: %v", err)
	}

	/* register cleanup */
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(
			context.Background(), 5*time.Second,
		)
		defer cancel()

		_, err := pool.Exec(ctx,
			"DELETE FROM users WHERE id = $1", user.ID)

		if err != nil {
			t.Errorf("Cleanup failed: %v", err)
		}
	})

	/* retrieve user */
	retrievedUser, err := repo.GetByEmail(ctx, email)

	if err != nil {
		t.Fatalf("User retrieval failed: %v", err)
	}

	/* verify returned fields */
	if user.ID != retrievedUser.ID {
		t.Errorf("Expected %v, got %v", user.ID, retrievedUser.ID)
	}

	if user.Email != retrievedUser.Email {
		t.Errorf("Expected %v, got %v", user.Email, retrievedUser.Email)
	}

	if user.PasswordHash != retrievedUser.PasswordHash {
		t.Error("Password hashes do not match")
	}

	if !user.CreatedAt.Equal(retrievedUser.CreatedAt) {
		t.Errorf("Expected %v, got %v",
			user.CreatedAt, retrievedUser.CreatedAt)
	}
}

func TestUserRepositoryGetByEmailNotFound(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewUserRepository(pool)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	/* generate email without creating a user */
	email := fmt.Sprintf(
		"test-%d@example.com",
		time.Now().UnixNano(),
	)

	/* attempt to retrieve nonexistent user */
	_, err := repo.GetByEmail(ctx, email)

	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("Expected %v, got %v", ErrUserNotFound, err)
	}
}