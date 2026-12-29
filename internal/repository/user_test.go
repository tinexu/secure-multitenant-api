package repository

import (
    "context"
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