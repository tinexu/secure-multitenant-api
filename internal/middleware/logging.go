package middleware

import (
	"log/slog"
	"net/http"
	"time"
)

type responseRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (rr *responseRecorder) WriteHeader(code int) {
	rr.statusCode = code

	rr.ResponseWriter.WriteHeader(code)
}

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			/* record request's start time */
			requestStart := time.Now()

			/* initialize a responseRecorder */
			rr := &responseRecorder{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
			}

			/* execute next handler using recorder instead of original response writer */
			next.ServeHTTP(rr, r)

			/* compute request duration */
			duration := time.Since(requestStart)

			reqID := GetRequestID(r.Context())

			slog.Info("HTTP Request",
				"method", r.Method,
				"request_id", reqID,
				"Duration", duration.Milliseconds(),
				"Response status", rr.statusCode)
		},
	)
}
