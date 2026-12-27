package main

import (
	"github.com/tinexu/secure-multitenant-api/internal/middleware"
	"log"
	"net/http"
	"time"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "ok"}`))
}

/* separation of concerns function */
func newRouter() *http.ServeMux {
	/* initialize new servemux router */
	mux := http.NewServeMux()

	/* register the health endpoint */
	mux.HandleFunc("GET /health", healthHandler)

	/* return the router */
	return mux
}

func main() {
	mux := newRouter()

	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           middleware.RequestID(middleware.Logging(middleware.SecurityHeaders(mux))),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	log.Fatal(server.ListenAndServe())
}
