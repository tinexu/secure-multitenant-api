package repository

import (
    "context"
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
	cancel()

	if err != nil {
		t.Fatalf("Database initialization failed")
	}

	/* register pool for cleanup */
	t.Cleanup(func() {
		pool.Close()
	})

	return pool
}