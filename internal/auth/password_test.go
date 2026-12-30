package auth

import (
    "fmt"
    "strings"
    "testing"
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

/* password verification tests */
func TestVerifyPasswordCorrect(t *testing.T) {
	password := "TestPassword123!"
	hash, err := HashPassword(password)

	if err != nil {
		t.Fatalf("Password hashing failed: %v", err)
	}

	res, err := VerifyPassword(password, hash)

	if err != nil {
		t.Fatalf("Password verification failed: %v", err)
	}

	if !res {
		t.Fatal("Correct password was rejected")
	}
}

func TestVerifyPasswordIncorrect(t *testing.T) {
	password := "TestPassword123!"
	hash, err := HashPassword(password)

	if err != nil {
		t.Fatalf("Password hashing failed: %v", err)
	}

	password2 := "testpassword456!"

	res, err := VerifyPassword(password2, hash)

	if err != nil {
		t.Fatalf("Password verification failed: %v", err)
	}

	if res {
		t.Fatal("Incorrect password was accepted")
	}
}

func TestVerifyPasswordMalformedHash(t *testing.T) {
	password := "TestPassword123!"
	hash := "invalid-hash"

	res, err := VerifyPassword(password, hash)

	if err == nil {
		t.Fatal("Invalid hash accepted")
	}

	if res {
		t.Fatal("Invalid hash accepted")
	}
}

func TestVerifyPasswordInvalidParameters(t *testing.T) {
	password := "TestPassword123!"
	hash, err := HashPassword(password)

	if err != nil {
		t.Fatalf("Password hashing failed: %v", err)
	}

	/* split hash into its components */
	parts := strings.Split(hash, "$")

	if len(parts) != 6 {
		t.Fatal("Invalid password hash format")
	}

	invalidMemory := 20 * 1024
	parts[3] = fmt.Sprintf(
		"m=%d,t=%d,p=%d",
		invalidMemory,
		iterations,
		parallelism,
	)
	reHash := strings.Join(parts, "$")

	res, err := VerifyPassword(password, reHash)

	if err == nil {
		t.Fatal("Invalid memory accepted")
	}

	if res {
		t.Fatal("Invalid memory accepted")
	}
}