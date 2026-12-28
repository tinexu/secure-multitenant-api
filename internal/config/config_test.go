package config

import "testing"

/* test missing database url */
func TestLoadMissingDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")

	_, err := Load()

	if err == nil {
		t.Errorf("Expected an error to be returned")
	}
}

/* default server address */
func TestLoadDefaultServerAddr(t *testing.T) {
	t.Setenv("DATABASE_URL", "test-database-url")
	t.Setenv("SERVER_ADDR", "")

	cfg, err := Load()

	if err != nil {
		t.Errorf("Expected no error to be returned")
	}

	if cfg.ServerAddr != "127.0.0.1:8080" {
		t.Errorf("Expected %v, got %v", "127.0.0.1:8080", cfg.ServerAddr)
	}

	if cfg.DatabaseURL != "test-database-url" {
		t.Errorf("Expected %v, got %v", "test-database-url", cfg.DatabaseURL)
	}
}

/* custom server address */
func TestLoadCustomServerAddr(t *testing.T) {
	t.Setenv("DATABASE_URL", "test-database-url")
	t.Setenv("SERVER_ADDR", "127.0.0.1:9090")

	cfg, err := Load()

	if err != nil {
		t.Errorf("Expected no error to be returned")
	}

	if cfg.ServerAddr != "127.0.0.1:9090" {
		t.Errorf("Expected %v, got %v", "127.0.0.1:9090", cfg.ServerAddr)
	}
}
