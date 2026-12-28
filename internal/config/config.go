package config

import (
    "os"
    "errors"
)

/* struct to be defined */
type Config struct {
    DatabaseURL string
    ServerAddr  string
}

func Load() (Config, error) {
	/* get the database_url */
	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}

	/* get the server_addr */
	serverAddr := os.Getenv("SERVER_ADDR")

	if serverAddr == "" {
		serverAddr = "127.0.0.1:8080"
	}

	cfg := Config{
		DatabaseURL: databaseURL,
		ServerAddr:  serverAddr,
	}

	return cfg, nil
}