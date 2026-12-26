package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

type contextKey string

const requestIDKey contextKey = "request_id"

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			/* generate 16 random bytes */
			bytes := make([]byte, 16)
			_, err := rand.Read(bytes)

			if err != nil {
				http.Error(w, "Internal server error", 500)
				return
			}

			/* convert bytes to hexadecimal string */
			id := hex.EncodeToString(bytes)

			/* set response header */
			w.Header().Set("X-Request-ID", id)

			ctx := context.WithValue(r.Context(), requestIDKey, id)

			next.ServeHTTP(w, r.WithContext(ctx))
		},
	)
}

func GetRequestID(ctx context.Context) string {
	id, ok := ctx.Value(requestIDKey).(string)

	if !ok {
		return ""
	}

	return id
}
