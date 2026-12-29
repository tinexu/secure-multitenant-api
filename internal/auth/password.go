package auth

import (
    "crypto/rand"
    "encoding/base64"
    "fmt"
	"crypto/subtle"
	"strings"

    "golang.org/x/crypto/argon2"
)

/* define parameters */
const (
    saltLength  = 16
    memory      = 19 * 1024
    iterations  = 2
    parallelism = 1
    keyLength   = 32
)

func HashPassword(password string) (string, error) {
	/* generate cryptographically random 16-byte salt */
	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}

	hash := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, keyLength)

	/* encode salt using base64.RawStdEncoding */
	saltEncoded := base64.RawStdEncoding.EncodeToString(salt)

	/* encode hash using base64.RawStdEncoding */
	hashEncoded := base64.RawStdEncoding.EncodeToString(hash)

	encodedHash := fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		memory,
		iterations,
		parallelism,
		saltEncoded,
		hashEncoded,
	)
	
	return encodedHash, nil
}

func VerifyPassword(password string, encodedHash string) (bool, error) {
	/* split encoded hash */
	parts := strings.Split(encodedHash, "$")

	/* verify that all components exist */
	if len(parts) != 6 {
		return false, fmt.Errorf("invalid password hash format")
	}

	/* verify that first component is empty */
	if parts[0] != "" {
		return false, fmt.Errorf("first component is invalid")
	}

	/* verify that the algorithm is argon2id */
	if parts[1] != "argon2id" {
		return false, fmt.Errorf("algorithm is invalid")
	}

	/* verify that the version matches the expected one */
	expectedVersion := fmt.Sprintf("v=%d", argon2.Version)
	if parts[2] != expectedVersion {
		return false, fmt.Errorf("version is invalid")
	}

	/* verify that parameters match configured constants */
	expectedParams := fmt.Sprintf(
		"m=%d,t=%d,p=%d",
		memory,
		iterations,
		parallelism,
	)
	
	if parts[3] != expectedParams {
		return false, fmt.Errorf("invalid argon2 parameters")
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, fmt.Errorf("error in decoding salt")
	}

	if len(salt) != saltLength {
		return false, fmt.Errorf("invalid salt")
	}

	storedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, fmt.Errorf("error in decoding hash")
	}

	if len(storedHash) != keyLength {
		return false, fmt.Errorf("invalid hash")
	}

	/* recompute hash */
	computedHash := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, keyLength)

	res := subtle.ConstantTimeCompare(computedHash, storedHash)
	if res == 1 {
		return true, nil
	}

	return false, nil
}