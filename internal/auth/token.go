package auth

import (
    "crypto/rand"
	"crypto/sha256"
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

func HashToken(token string) string {
	arr := sha256.Sum256([]byte(token))

	slice := arr[:]

	/* convert to hex */
	hexHash := hex.EncodeToString(slice)

	return hexHash
}