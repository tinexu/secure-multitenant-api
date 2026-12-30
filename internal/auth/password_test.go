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

/* test unique salts */
func TestHashPasswordUniqueSalt(t *testing.T) {
	/* define dummy password */
	password := "TestPassword123!"

	hash1, err1 := HashPassword(password)
	hash2, err2 := HashPassword(password)

	if err1 != nil {
		t.Fatalf("Password hashing failed: %v", err1)
	}

	if err2 != nil {
		t.Fatalf("Password hashing failed: %v", err2)
	}

	if hash1 == hash2 {
		t.Error("Identical passwords produced identical hashes")
	}

	parts1 := strings.Split(hash1, "$")
	parts2 := strings.Split(hash2, "$")

	if len(parts1) != 6 || len(parts2) != 6 {
		t.Fatal("Invalid password hash format")
	}

	salt1 := parts1[4]
	salt2 := parts2[4]

	if salt1 == salt2 {
		t.Errorf("Invalid salts")
	}
}