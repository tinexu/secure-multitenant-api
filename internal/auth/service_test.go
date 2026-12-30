package auth

import (
    "context"
    "testing"
    "time"

    "github.com/tinexu/secure-multitenant-api/internal/models"
)

type mockUserStore struct {
    user         models.User
    err          error
    createCalled bool
    receivedEmail string
    receivedHash  string
}

func (m *mockUserStore) Create(ctx context.Context, email string, passwordHash string,) (models.User, error) {
	/* populate the struct */
	m.createCalled = true
	m.receivedEmail = email
	m.receivedHash = passwordHash
	
	return m.user, m.err
}

func (m *mockUserStore) GetByEmail(ctx context.Context, email string,) (models.User, error) {
	return m.user, m.err
}