package auth

import (
	"encoding/hex"
	"testing"
)

/* test token generation */
func TestGenerateToken(t *testing.T) {
	token, err := GenerateToken()
	if err != nil {
		t.Fatalf("Token generation failed: %v", err)
	}

	if token == "" {
		t.Error("Token is empty")
	}

	if len(token) != 64 {
		t.Errorf("Expected %v, got %v", 64, len(token))
	}

	bytes, err := hex.DecodeString(token)
	if err != nil {
		t.Fatalf("Decoding of token failed: %v", err)
	}

	if len(bytes) != 32 {
		t.Errorf("Expected %v, got %v", 32, len(bytes))
	}
}

/* test token uniqueness */
func TestGenerateTokenUnique(t *testing.T) {
	seen := make(map[string]bool)

	for range 100 {
		token, err := GenerateToken()
		if err != nil {
			t.Fatalf("Token generation failed: %v", err)
		}

		if seen[token] {
			t.Fatal("Duplicate token generated")
		}

		seen[token] = true
	}
}

/* test deterministic token hashing */
func TestHashTokenDeterministic(t *testing.T) {
	token := "dummy-token"

	hash1 := HashToken(token)
	hash2 := HashToken(token)

	if hash1 != hash2 {
		t.Error("Hashes are different")
	}

	if hash1 == token {
		t.Fatalf("Hashing failed")
	}

	if hash2 == token {
		t.Fatalf("Hashing failed")
	}

	if len(hash1) != 64 {
		t.Errorf("Expected %v, got %v", 64, len(hash1))
	}

	if len(hash2) != 64 {
		t.Errorf("Expected %v, got %v", 64, len(hash2))
	}

	_, err1 := hex.DecodeString(hash1)
	if err1 != nil {
		t.Error("Hash are not valid hex")
	}

	_, err2 := hex.DecodeString(hash2)
	if err2 != nil {
		t.Error("Hash are not valid hex")
	}
}

func TestHashTokenDifferentInputs(t *testing.T) {
	token1 := "dummy-token-one"
	token2 := "dummy-token-two"

	hash1 := HashToken(token1)
	hash2 := HashToken(token2)

	if hash1 == hash2 {
		t.Error("Expected hashes to be different")
	}
}