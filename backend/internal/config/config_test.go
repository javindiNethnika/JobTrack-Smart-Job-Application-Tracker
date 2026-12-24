package config

import (
	"strings"
	"testing"
)

func TestLoadFromUsesDefaultsAndEnvironment(t *testing.T) {
	values := map[string]string{
		"DB_PASSWORD": "local-secret",
		"DB_PORT":     "5544",
		"APP_ENV":     "test",
	}

	cfg, err := LoadFrom(func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	})
	if err != nil {
		t.Fatalf("LoadFrom() error = %v", err)
	}
	if cfg.Environment != "test" || cfg.ServerAddr != ":8080" {
		t.Fatalf("unexpected application config: %+v", cfg)
	}
	if cfg.DatabasePort != 5544 || cfg.DatabaseHost != "localhost" {
		t.Fatalf("unexpected database config: %+v", cfg)
	}
}

func TestLoadFromRejectsMissingPassword(t *testing.T) {
	_, err := LoadFrom(func(string) (string, bool) { return "", false })
	if err == nil || !strings.Contains(err.Error(), "DB_PASSWORD") {
		t.Fatalf("expected a DB_PASSWORD validation error, got %v", err)
	}
}

func TestLoadFromRejectsInvalidDatabasePort(t *testing.T) {
	values := map[string]string{"DB_PASSWORD": "local-secret", "DB_PORT": "70000"}
	_, err := LoadFrom(func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	})
	if err == nil || !strings.Contains(err.Error(), "DB_PORT") {
		t.Fatalf("expected a DB_PORT validation error, got %v", err)
	}
}
