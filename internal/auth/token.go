package auth

import (
    "crypto/rand"
    "encoding/hex"
    "fmt"
)

const tokenLength = 32

func GenerateToken() (string, error) {
	/* allocate 32-byte slice */
	slice := make([]byte, tokenLength)

	/* populate it */
	_, err := rand.Read(slice)
	if err != nil {
		return "", fmt.Errorf("token generation failed: %w", err)
	}

	/* convert bytes to hex string */
	token := hex.EncodeToString(slice)

	return token, nil
}	