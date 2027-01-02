package repository

import (
    "context"
    "errors"
    "fmt"
    "strings"
    "testing"
    "time"

    "github.com/tinexu/secure-multitenant-api/internal/models"
)

func TestSessionRepositoryCreate(t *testing.T) {
	/* initialize database pool */
	pool := setupTestDB(t)

	userRepo := NewUserRepository(pool)
	sessionRepo := NewSessionRepository(pool)

	/* five-second timeout context */
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	/* create test user */
	email := fmt.Sprintf(
		"test-%d@example.com",
		time.Now().UnixNano(),
	)
	passwordHash := "test-password-hash"
	
	user, err := userRepo.Create(ctx, email, passwordHash)
	
	if err != nil {
		t.Fatalf("User creation failed: %v", err)
	}

	/* register cleanup for test user */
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

	/* session inputs */
	tokenHash := strings.Repeat("a", 64)
	expiresAt := time.Now().Add(time.Hour).UTC().Truncate(time.Microsecond)

	session, err := sessionRepo.Create(ctx, user.ID, tokenHash, expiresAt)

	if err != nil {
		t.Fatalf("Session create failed: %v", err)
	}

	if session.ID == "" {
		t.Errorf("Session ID is empty")
	}

	if session.UserID != user.ID {
		t.Errorf("Expected %v, got %v", user.ID, session.UserID)
	}

	if session.TokenHash != tokenHash {
		t.Errorf("Expected %v, got %v", tokenHash, session.TokenHash)
	}

	if session.CreatedAt.IsZero() {
		t.Error("Creation time is zero")
	}

	if !session.ExpiresAt.Equal(expiresAt) {
		t.Errorf("Expected %v, got %v", expiresAt, session.ExpiresAt)
	}

	if session.RevokedAt != nil {
		t.Errorf("Expected %v, got %v", nil, session.RevokedAt)
	}
}

func TestSessionRepositoryGetActiveByTokenHash(t *testing.T) {
	/* initialize repositories */
	pool := setupTestDB(t)

	userRepo := NewUserRepository(pool)
	sessionRepo := NewSessionRepository(pool)

	/* create test user */
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	/* create test user */
	email := fmt.Sprintf(
		"test-%d@example.com",
		time.Now().UnixNano(),
	)
	passwordHash := "test-password-hash"
	
	user, err := userRepo.Create(ctx, email, passwordHash)
	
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

	/* session inputs */
	tokenHash := strings.Repeat("a", 64)
	expiresAt := time.Now().Add(time.Hour).UTC().Truncate(time.Microsecond)

	/* create original session */
	originalSession, err := sessionRepo.Create(
		ctx, user.ID, tokenHash, expiresAt,
	)
	
	if err != nil {
		t.Fatalf("Session creation failed: %v", err)
	}

	/* retrieve that original session */
	session, err := sessionRepo.GetActiveByTokenHash(ctx, tokenHash)

	if err != nil {
		t.Fatalf("Session retrieval failed: %v", err)
	}

	if session.UserID != user.ID {
		t.Errorf("Expected %v, got %v", user.ID, session.UserID)
	}

	if session.TokenHash != tokenHash {
		t.Errorf("Expected %v, got %v", tokenHash, session.TokenHash)
	}

	if session.ID != originalSession.ID {
		t.Error("Session ID mismatch")
	}
	
	if !session.CreatedAt.Equal(originalSession.CreatedAt) {
		t.Error("Session creation time mismatch")
	}

	if !session.ExpiresAt.Equal(expiresAt) {
		t.Errorf("Expected %v, got %v", expiresAt, session.ExpiresAt)
	}

	if session.RevokedAt != nil {
		t.Errorf("Expected %v, got %v", nil, session.RevokedAt)
	}
}

func TestSessionRepositoryExpiredSession(t *testing.T) {
	/* initialize repositories */
	pool := setupTestDB(t)

	userRepo := NewUserRepository(pool)
	sessionRepo := NewSessionRepository(pool)

	/* create test user */
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	/* create test user */
	email := fmt.Sprintf(
		"test-%d@example.com",
		time.Now().UnixNano(),
	)
	passwordHash := "test-password-hash"
	
	user, err := userRepo.Create(ctx, email, passwordHash)
	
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

	/* session inputs */
	tokenHash := strings.Repeat("a", 64)
	expiresAt := time.Now().Add(time.Hour).UTC().Truncate(time.Microsecond)

	originalSession, err := sessionRepo.Create(
		ctx, user.ID, tokenHash, expiresAt,
	)
	
	if err != nil {
		t.Fatalf("Session creation failed: %v", err)
	}

	/* simulate expiration */
	_, err = pool.Exec(ctx, `
    	UPDATE sessions
    	SET created_at = NOW() - INTERVAL '2 hours',
        	expires_at = NOW() - INTERVAL '1 hour'
    	WHERE id = $1
	`, originalSession.ID)
	if err != nil {
		t.Fatalf("Expiration simulation failed: %v", err)
	}

	session, err := sessionRepo.GetActiveByTokenHash(ctx, tokenHash)
	if !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("Expected ErrSessionNotFound, got %v", err)
	}

	if session != (models.Session{}) {
		t.Errorf("Expected empty session on return")
	}
}

func TestSessionRepositoryRevokedSession(t *testing.T) {
	/* initialize repositories */
	pool := setupTestDB(t)

	userRepo := NewUserRepository(pool)
	sessionRepo := NewSessionRepository(pool)

	/* create test user */
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	/* create test user */
	email := fmt.Sprintf(
		"test-%d@example.com",
		time.Now().UnixNano(),
	)
	passwordHash := "test-password-hash"
	
	user, err := userRepo.Create(ctx, email, passwordHash)
	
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

	/* valid and unexpired session */
	tokenHash := strings.Repeat("a", 64)
	expiresAt := time.Now().Add(time.Hour).UTC().Truncate(time.Microsecond)

	_, err = sessionRepo.Create(
		ctx, user.ID, tokenHash, expiresAt,
	)

	if err != nil {
		t.Fatalf("Session creation failed: %v", err)
	}

	err = sessionRepo.Revoke(ctx, tokenHash)
	if err != nil {
		t.Fatalf("Session revocation failed: %v", err)
	}

	session, err := sessionRepo.GetActiveByTokenHash(ctx, tokenHash)
	if !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("Expected ErrSessionNotFound, got %v", err)
	}

	if session != (models.Session{}) {
		t.Errorf("Expected empty session on return")
	}
}

func TestSessionRepositoryRevokeIdempotent(t *testing.T) {
	/* initialize repositories */
	pool := setupTestDB(t)

	userRepo := NewUserRepository(pool)
	sessionRepo := NewSessionRepository(pool)

	/* create test user */
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	/* create test user */
	email := fmt.Sprintf(
		"test-%d@example.com",
		time.Now().UnixNano(),
	)
	passwordHash := "test-password-hash"
	
	user, err := userRepo.Create(ctx, email, passwordHash)
	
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

	/* valid and unexpired session */
	tokenHash := strings.Repeat("a", 64)
	expiresAt := time.Now().Add(time.Hour).UTC().Truncate(time.Microsecond)

	_, err = sessionRepo.Create(
		ctx, user.ID, tokenHash, expiresAt,
	)

	if err != nil {
		t.Fatalf("Session creation failed: %v", err)
	}

	/* first revocation */
	err = sessionRepo.Revoke(ctx, tokenHash)
	if err != nil {
		t.Fatalf("Session revocation failed: %v", err)
	}

	/* second revocation */
	err = sessionRepo.Revoke(ctx, tokenHash)
	if err != nil {
		t.Fatalf("Session revocation failed: %v", err)
	}

	session, err := sessionRepo.GetActiveByTokenHash(ctx, tokenHash)
	if !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("Expected ErrSessionNotFound, got %v", err)
	}

	if session != (models.Session{}) {
		t.Errorf("Expected empty session on return")
	}
}

func TestSessionRepositoryRevokeAllByUserID(t *testing.T) {
    pool := setupTestDB(t)

    userRepo := NewUserRepository(pool)
    sessionRepo := NewSessionRepository(pool)

    ctx, cancel := context.WithTimeout(
        context.Background(),
        5*time.Second,
    )
    defer cancel()

    /* create users and register cleanup */
    createUser := func(name string) models.User {
        t.Helper()

        email := fmt.Sprintf(
            "%s-%d@example.com",
            name,
            time.Now().UnixNano(),
        )

        user, err := userRepo.Create(ctx, email, "test-password-hash")
        if err != nil {
            t.Fatalf("User creation failed: %v", err)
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

        return user
    }

    alice := createUser("alice")
    bob := createUser("bob")

    tokenHash1 := strings.Repeat("a", 64)
    tokenHash2 := strings.Repeat("b", 64)
    tokenHash3 := strings.Repeat("c", 64)

    expiresAt := time.Now().Add(time.Hour).UTC().Truncate(time.Microsecond)

    /* create all three sessions */
    sessions := []struct {
        userID    string
        tokenHash string
    }{
        {alice.ID, tokenHash1},
        {alice.ID, tokenHash2},
        {bob.ID, tokenHash3},
    }

    for _, tc := range sessions {
        _, err := sessionRepo.Create(
            ctx, tc.userID, tc.tokenHash, expiresAt,
        )

        if err != nil {
            t.Fatalf("Session creation failed: %v", err)
        }
    }

    /* revoke all of Alice's sessions */
    err := sessionRepo.RevokeAllByUserID(ctx, alice.ID)
    if err != nil {
        t.Fatalf("Session revocation failed: %v", err)
    }

    /* verify both of Alice's sessions are revoked */
    for _, tokenHash := range []string{tokenHash1, tokenHash2} {
        session, err := sessionRepo.GetActiveByTokenHash(ctx, tokenHash)

        if !errors.Is(err, ErrSessionNotFound) {
            t.Errorf("Expected ErrSessionNotFound, got %v", err)
        }

        if session != (models.Session{}) {
            t.Error("Expected empty session")
        }
    }

    /* verify Bob's session remains active */
    bobSession, err := sessionRepo.GetActiveByTokenHash(ctx, tokenHash3)
    if err != nil {
        t.Fatalf("Bob's session retrieval failed: %v", err)
    }

    if bobSession.UserID != bob.ID {
        t.Error("Bob's session has incorrect user ID")
    }

    if bobSession.RevokedAt != nil {
        t.Error("Bob's session was incorrectly revoked")
    }
}