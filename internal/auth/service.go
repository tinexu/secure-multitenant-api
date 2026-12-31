package auth

import (
    "context"
    "time"
	"strings"
	"net/mail"
	"fmt"
	"unicode/utf8"
	"errors"

	"github.com/tinexu/secure-multitenant-api/internal/repository"
    "github.com/tinexu/secure-multitenant-api/internal/models"
)

type UserStore interface {
    Create(ctx context.Context, email string, passwordHash string) (models.User, error)
    GetByEmail(ctx context.Context, email string) (models.User, error)
}

type AuthService struct {
    users UserStore
	dummyHash string
}

type PublicUser struct {
    ID        string    `json:"id"`
    Email     string    `json:"email"`
    CreatedAt time.Time `json:"created_at"`
}

/*
- Generate a dummy hash using HashPassword("dummy-password-not-for-authentication").
- [ ] Return an error if hashing fails.
- [ ] Initialize both users and dummyHash.
- [ ] Return the service and nil.
*/

/* constructor */
func NewAuthService(users UserStore) (*AuthService, error) {
	hash, err := HashPassword("dummy-password-not-for-authentication")
	if err != nil {
		return &AuthService{}, fmt.Errorf("password hashing failed: %w", err)
	}

	return &AuthService{
        users:     users,
        dummyHash: hash,
    }, nil
}

/* sentinel errors */
var ErrInvalidCredentials = errors.New("invalid email or password")

/* normalize email helper */
func normalizeEmail(email string) (string, error) {
	/* trim whitespace */
	cleanEmail := strings.TrimSpace(email)

	/* convert email to lowercase */
	cleanEmailLower := strings.ToLower(cleanEmail)

	/* reject empty emails */
	if cleanEmailLower == "" {
		return "", fmt.Errorf("invalid email")
	}

	/* validate email */
	addr, err := mail.ParseAddress(cleanEmailLower)
	if err != nil {
		return "", fmt.Errorf("invalid email")
	}

	if addr.Address != cleanEmailLower {
		return "", fmt.Errorf("mismatched address")
	}

	return cleanEmailLower, nil
}

func (s *AuthService) Register(ctx context.Context, email string, password string) (PublicUser, error) {
	cleanEmailLower, err := normalizeEmail(email)
	if err != nil {
		return PublicUser{}, fmt.Errorf("email normalization failed: %w", err)
	}

	passwordLength := utf8.RuneCountInString(password)

	if passwordLength < 15 || passwordLength > 128 {
		return PublicUser{}, fmt.Errorf("invalid password")
	}

	hash, err := HashPassword(password)
	if err != nil {
		return PublicUser{}, fmt.Errorf("password hashing failed: %w", err)
	}

	/* create user using password hash */
	user, err := s.users.Create(ctx, cleanEmailLower, hash)
	if err != nil {
		return PublicUser{}, fmt.Errorf("user creation failed: %w", err)
	}

	/* populate struct with respective values */
	var publicUser PublicUser
	publicUser.ID = user.ID
	publicUser.Email = user.Email
	publicUser.CreatedAt = user.CreatedAt

	return publicUser, nil
}

/*
- [ ] Otherwise, construct and return a PublicUser containing the user's ID, email, and creation time.
*/

func (s *AuthService) Login(ctx context.Context, email string, password string) (PublicUser, error) {
	normalizedEmail, err := normalizeEmail(email)
	if err != nil {
		return PublicUser{}, ErrInvalidCredentials
	}

	passwordLength := utf8.RuneCountInString(password)
	if passwordLength == 0 || passwordLength > 128 {
    	return PublicUser{}, ErrInvalidCredentials
	}

	user, err := s.users.GetByEmail(ctx, normalizedEmail)
	if errors.Is(err, repository.ErrUserNotFound) {
		_, verifyErr := VerifyPassword(password, s.dummyHash)
	
		if verifyErr != nil {
			return PublicUser{}, fmt.Errorf("dummy verification failed: %w", verifyErr)
		}
	
		return PublicUser{}, ErrInvalidCredentials
	}
	
	if err != nil {
		return PublicUser{}, fmt.Errorf("user lookup failed: %w", err)
	}

	res, err := VerifyPassword(password, user.PasswordHash)
	if err != nil {
		return PublicUser{}, fmt.Errorf("verification failed: %w", err)
	}

	if !res {
		return PublicUser{}, ErrInvalidCredentials
	}

	/* populate struct with respective values */
	var publicUser PublicUser
	publicUser.ID = user.ID
	publicUser.Email = user.Email
	publicUser.CreatedAt = user.CreatedAt

	return publicUser, nil
}