package auth

import (
    "crypto/rand"
    "encoding/base64"
    "fmt"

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