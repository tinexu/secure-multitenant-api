package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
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