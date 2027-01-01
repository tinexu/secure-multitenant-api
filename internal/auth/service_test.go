package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/tinexu/secure-multitenant-api/internal/models"
	"github.com/tinexu/secure-multitenant-api/internal/repository"
)

type mockUserStore struct {
	user             models.User
	err              error
	createCalled     bool
	receivedEmail    string
	receivedHash     string
	getByEmailCalled bool
}

func (m *mockUserStore) Create(ctx context.Context, email string, passwordHash string) (models.User, error) {
	/* populate the struct */
	m.createCalled = true
	m.receivedEmail = email
	m.receivedHash = passwordHash

	return m.user, m.err
}

func (m *mockUserStore) GetByEmail(ctx context.Context, email string) (models.User, error) {
	m.getByEmailCalled = true
	m.receivedEmail = email

	return m.user, m.err
}

func TestRegisterSuccess(t *testing.T) {
	/* initialize mock repository */
	mock := &mockUserStore{
		user: models.User{
			ID:        "test-user-id",
			Email:     "alice@example.com",
			CreatedAt: time.Now(),
		},
	}

	/* initialize the service */
	authService, err := NewAuthService(mock)
	if err != nil {
		t.Fatalf("Service initialization failed: %v", err)
	}

	/* test inputs */
	email := "  Alice@Example.com  "
	password := "TestPassword123!"

	ctx := context.Background()
	publicUser, err := authService.Register(ctx, email, password)

	/* assertions */
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	if !mock.createCalled {
		t.Errorf("Expected %v, got %v", true, mock.createCalled)
	}

	if mock.receivedEmail != "alice@example.com" {
		t.Errorf("Expected %v, got %v", "alice@example.com", mock.receivedEmail)
	}

	if mock.receivedHash == password {
		t.Fatal("Repository received plaintext password")
	}

	res, err := VerifyPassword(password, mock.receivedHash)
	if err != nil {
		t.Fatalf("Verification failed: %v", err)
	}

	if !res {
		t.Fatal("Generated hash does not match original password")
	}

	if publicUser.ID != mock.user.ID {
		t.Error("User ID mismatch")
	}

	if publicUser.Email != mock.user.Email {
		t.Error("User email mismatch")
	}

	if !publicUser.CreatedAt.Equal(mock.user.CreatedAt) {
		t.Error("User creation time mismatch")
	}
}

func TestRegisterInvalidEmail(t *testing.T) {
	/* initialize mock repository */
	mock := &mockUserStore{}

	/* initialize the service */
	authService, err := NewAuthService(mock)
	if err != nil {
		t.Fatalf("Service initialization failed: %v", err)
	}

	/* test inputs */
	email := "invalid-email"
	password := "TestPassword123!"

	ctx := context.Background()
	_, err = authService.Register(ctx, email, password)

	if err == nil {
		t.Errorf("Expected error to be returned")
	}

	if mock.createCalled {
		t.Errorf("Expected createdCalled to be false")
	}
}

func TestRegisterShortPassword(t *testing.T) {
	/* initialize mock repository */
	mock := &mockUserStore{}

	/* initialize the service */
	authService, err := NewAuthService(mock)
	if err != nil {
		t.Fatalf("Service initialization failed: %v", err)
	}

	email := "alice@example.com"
	password := "short123"

	ctx := context.Background()
	_, err = authService.Register(ctx, email, password)

	if err == nil {
		t.Errorf("Expected error to be returned")
	}

	if mock.createCalled {
		t.Errorf("Expected createdCalled to be false")
	}
}

func TestRegisterLongPassword(t *testing.T) {
	/* initialize mock repository */
	mock := &mockUserStore{}

	/* initialize the service */
	authService, err := NewAuthService(mock)
	if err != nil {
		t.Fatalf("Service initialization failed: %v", err)
	}

	email := "alice@example.com"
	password := strings.Repeat("a", 129)

	ctx := context.Background()
	_, err = authService.Register(ctx, email, password)

	if err == nil {
		t.Errorf("Expected error to be returned")
	}

	if mock.createCalled {
		t.Errorf("Expected createdCalled to be false")
	}
}

/* simulate a database failure with valid inputs */
func TestRegisterRepositoryFailure(t *testing.T) {
	expectedErr := errors.New("database unavailable")

	mock := &mockUserStore{
		err: expectedErr,
	}

	/* initialize the service */
	authService, err := NewAuthService(mock)
	if err != nil {
		t.Fatalf("Service initialization failed: %v", err)
	}

	/* valid inputs */
	email := "alice@example.com"
	password := "TestPassword123!"

	ctx := context.Background()
	publicUser, err := authService.Register(ctx, email, password)

	if err == nil {
		t.Errorf("Expected error to be returned")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("Expected wrapped repository error, got %v", err)
	}

	if !mock.createCalled {
		t.Errorf("Expected createdCalled to be true")
	}

	if publicUser != (PublicUser{}) {
		t.Errorf("Expected empty publicUser")
	}
}

func TestLoginSuccess(t *testing.T) {
	password := "TestPassword123!"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("Password hashing failed: %v", err)
	}

	/* initialize mock repository */
	mock := &mockUserStore{
		user: models.User{
			ID:           "test-user-id",
			Email:        "alice@example.com",
			PasswordHash: hash,
			CreatedAt:    time.Now(),
		},
	}

	/* initialize the service */
	authService, err := NewAuthService(mock)
	if err != nil {
		t.Fatalf("Service initialization failed: %v", err)
	}

	ctx := context.Background()
	user, err := authService.Login(ctx, "  Alice@Example.com  ", password)

	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	if !mock.getByEmailCalled {
		t.Errorf("Expected getByEmailCalled to be true")
	}

	if mock.receivedEmail != "alice@example.com" {
		t.Errorf("Expected %v, got %v", "alice@example.com", mock.receivedEmail)
	}

	if mock.user.ID != user.ID {
		t.Errorf("Expected %v, got %v", mock.user.ID, user.ID)
	}

	if mock.user.Email != user.Email {
		t.Errorf("Expected %v, got %v", mock.user.Email, user.Email)
	}

	if !mock.user.CreatedAt.Equal(user.CreatedAt) {
		t.Errorf("Expected %v, got %v", mock.user.CreatedAt, user.CreatedAt)
	}
}

func TestLoginIncorrectPassword(t *testing.T) {
	password := "TestPassword123!"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("Password hashing failed: %v", err)
	}

	/* initialize mock repository */
	mock := &mockUserStore{
		user: models.User{
			ID:           "test-user-id",
			Email:        "alice@example.com",
			PasswordHash: hash,
			CreatedAt:    time.Now(),
		},
	}

	/* initialize the service */
	authService, err := NewAuthService(mock)
	if err != nil {
		t.Fatalf("Service initialization failed: %v", err)
	}

	ctx := context.Background()
	incorrectPassword := "TestPassword456!"
	user, err := authService.Login(ctx, "alice@example.com", incorrectPassword)

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Expected ErrInvalidCredentials, got %v", err)
	}

	if !mock.getByEmailCalled {
		t.Errorf("Expected getByEmailCalled to be true")
	}

	if user != (PublicUser{}) {
		t.Errorf("Expected empty user on return")
	}
}

/* nonexistent user */
func TestLoginUserNotFound(t *testing.T) {
	mock := &mockUserStore{
		err: repository.ErrUserNotFound,
	}

	/* initialize the service */
	authService, err := NewAuthService(mock)
	if err != nil {
		t.Fatalf("Service initialization failed: %v", err)
	}

	email := "nonexistent@example.com"
	password := "TestPassword123!"

	ctx := context.Background()
	user, err := authService.Login(ctx, email, password)

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Expected ErrInvalidCredentials, got %v", err)
	}

	if !mock.getByEmailCalled {
		t.Errorf("Expected getByEmailCalled to be true")
	}

	if user != (PublicUser{}) {
		t.Errorf("Expected empty user on return")
	}
}

func TestLoginRepositoryFailure(t *testing.T) {
	/* simulate database outage */
	expectedErr := errors.New("database unavailable")

	mock := &mockUserStore{
		err: expectedErr,
	}

	/* initialize the service */
	authService, err := NewAuthService(mock)
	if err != nil {
		t.Fatalf("Service initialization failed: %v", err)
	}

	email := "alice@example.com"
	password := "TestPassword123!"

	ctx := context.Background()
	user, err := authService.Login(ctx, email, password)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("Expected expectedErr, got %v", err)
	}

	if errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Expected ErrInvalidCredentials to be false")
	}

	if !mock.getByEmailCalled {
		t.Errorf("Expected getByEmailCalled to be true")
	}

	if user != (PublicUser{}) {
		t.Errorf("Expected empty user on return")
	}
}

/* corrupted stored password hash test */
func TestLoginMalformedStoredHash(t *testing.T) {
	mock := &mockUserStore{
		user: models.User{
			ID:           "test-user-id",
			Email:        "alice@example.com",
			PasswordHash: "invalid-hash",
			CreatedAt:    time.Now(),
		},
	}

	/* initialize the service */
	authService, err := NewAuthService(mock)
	if err != nil {
		t.Fatalf("Service initialization failed: %v", err)
	}

	email := "alice@example.com"
	password := "TestPassword123!"

	ctx := context.Background()
	user, err := authService.Login(ctx, email, password)

	if err == nil {
		t.Fatal("Expected error for malformed stored hash")
	}

	if errors.Is(err, ErrInvalidCredentials) {
		t.Fatal("Malformed hash incorrectly classified as invalid credentials")
	}

	if !mock.getByEmailCalled {
		t.Errorf("Expected getByEmailCalled to be true")
	}

	if user != (PublicUser{}) {
		t.Errorf("Expected empty user on return")
	}
}

/* invalid login input */
func TestLoginInvalidEmail(t *testing.T) {
	mock := &mockUserStore{}

	/* initialize the service */
	authService, err := NewAuthService(mock)
	if err != nil {
		t.Fatalf("Service initialization failed: %v", err)
	}

	email := "invalid-email"
	password := "TestPassword123!"

	ctx := context.Background()
	user, err := authService.Login(ctx, email, password)

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Expected ErrInvalidCredentials, got %v", err)
	}

	if mock.getByEmailCalled {
		t.Errorf("Expected getByEmailCalled to be false")
	}

	if user != (PublicUser{}) {
		t.Errorf("Expected empty user on return")
	}
}

func TestLoginInvalidPasswordLength(t *testing.T) {
	tests := []struct {
		name     string
		password string
	}{
		{"empty password", ""},
		{"oversized password", strings.Repeat("a", 129)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			/* initialize mock repo */
			mock := &mockUserStore{}

			/* initialize the service */
			authService, err := NewAuthService(mock)
			if err != nil {
				t.Fatalf("Service initialization failed: %v", err)
			}

			ctx := context.Background()
			user, err := authService.Login(ctx, "alice@example.com", tc.password)

			if !errors.Is(err, ErrInvalidCredentials) {
				t.Errorf("Expected ErrInvalidCredentials to be true")
			}

			if mock.getByEmailCalled {
				t.Errorf("Expected getByEmailCalled to be false")
			}

			if user != (PublicUser{}) {
				t.Errorf("Expected empty user on return")
			}
		})
	}
}

func TestLoginDummyPasswordRejected(t *testing.T) {
	mock := &mockUserStore{
		err: repository.ErrUserNotFound,
	}

	/* initialize the service */
	authService, err := NewAuthService(mock)
	if err != nil {
		t.Fatalf("Service initialization failed: %v", err)
	}

	email := "nonexistent@example.com"
	password := "dummy-password-not-for-authentication"

	ctx := context.Background()
	user, err := authService.Login(ctx, email, password)

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("Expected ErrInvalidCredentials to be true")
	}

	if !mock.getByEmailCalled {
		t.Error("Expected getByEmailCalled to be true")
	}

	if user != (PublicUser{}) {
		t.Errorf("Expected empty user on return")
	}
}

func TestLoginDummyVerificationFailure(t *testing.T) {
	mock := &mockUserStore{
		err: repository.ErrUserNotFound,
	}

	/* initialize the service */
	authService, err := NewAuthService(mock)
	if err != nil {
		t.Fatalf("Service initialization failed: %v", err)
	}

	authService.dummyHash = "invalid-hash"

	email := "nonexistent@example.com"
	password := "TestPassword123!"

	ctx := context.Background()
	user, err := authService.Login(ctx, email, password)
	if err == nil {
		t.Fatal("Expected dummy verification to fail")
	}

	if errors.Is(err, ErrInvalidCredentials) {
		t.Fatal("Expected internal verification error, not invalid credentials")
	}

	if !mock.getByEmailCalled {
		t.Error("Expected getByEmailCalled to be true")
	}

	if user != (PublicUser{}) {
		t.Errorf("Expected empty user on return")
	}
}
