package auth

import (
    "crypto/rand"
    "encoding/base64"
    "fmt"
	"crypto/subtle"
	"strings"
	"testing"

    "golang.org/x/crypto/argon2"
)

/* test that hasing succeeds and returns a nonempty string different from the plaintext */
func TestHashPassword(t *testing.T) {
	password := "TestPassword123!"

	hash, err := HashPassword(password)

	if err != nil {
		t.Fatalf("Password hashing failed: %v", err)
	}

	if hash == "" || hash == password {
		t.Errorf("Invalid hash")
	}
}