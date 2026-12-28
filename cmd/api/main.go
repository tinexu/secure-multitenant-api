package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tinexu/secure-multitenant-api/internal/config"
	"github.com/tinexu/secure-multitenant-api/internal/database"
	"github.com/tinexu/secure-multitenant-api/internal/middleware"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "ok"}`))
}

/* separation of concerns function */
func newRouter(pool *pgxpool.Pool) *http.ServeMux {
	/* initialize new servemux router */
	mux := http.NewServeMux()

	/* register the health endpoint */
	mux.HandleFunc("GET /ready", readinessHandler(pool))

	/* return the router */
	return mux
}

func readinessHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			/* create timeout context */
			ctx, cancel := context.WithTimeout(
				r.Context(),
				2*time.Second,
			)

			defer cancel()

			err := pool.Ping(ctx)
			if err != nil {
				http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
				return
			}

			/* set appropriate json for successful response */
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status": "ready"}`))
		},
	)
}

func main() {
	/* load configuration */
	cfg, err := config.Load()

	/* check configuration error */
	if err != nil {
		log.Fatal("Configuration loading failed")
	}

	/* create timeout context */
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	/* initialize database pool */
	pool, err := database.NewPool(ctx, cfg.DatabaseURL)

	/* cancel startup context */
	cancel()

	/* check database connection error */
	if err != nil {
		log.Fatal("Database connection failed")
	}

	/* defer pool.Close() */
	defer pool.Close()

	/* log successful database connection */
	log.Println("Database connected successfully")

	mux := newRouter(pool)

	server := &http.Server{
		Addr:              cfg.ServerAddr,
		Handler:           middleware.RequestID(middleware.Logging(middleware.SecurityHeaders(mux))),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	log.Fatal(server.ListenAndServe())
}
