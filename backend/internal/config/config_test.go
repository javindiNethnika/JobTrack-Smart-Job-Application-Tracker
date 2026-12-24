package config

import "testing"

func TestLoadRequiresDatabaseAndStrongJWTSecret(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("JWT_SECRET", "")
	if _, err := Load(); err == nil {
		t.Fatal("Load() succeeded without DATABASE_URL")
	}

	t.Setenv("DATABASE_URL", "postgres://localhost/careerpilot")
	t.Setenv("JWT_SECRET", "too-short")
	if _, err := Load(); err == nil {
		t.Fatal("Load() succeeded with a short JWT_SECRET")
	}
}

func TestLoadUsesDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/careerpilot")
	t.Setenv("JWT_SECRET", "a-secret-that-is-long-enough-for-tests")
	t.Setenv("API_ADDRESS", "")
	t.Setenv("OLLAMA_URL", "")
	t.Setenv("OLLAMA_MODEL", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Address != ":8080" || cfg.OllamaURL != "http://localhost:11434" || cfg.OllamaModel != "llama3.2" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}
