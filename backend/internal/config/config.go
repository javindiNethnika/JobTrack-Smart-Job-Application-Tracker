package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Environment     string
	ServerAddr      string
	DatabaseHost    string
	DatabasePort    int
	DatabaseUser    string
	DatabasePass    string
	DatabaseName    string
	DatabaseSSLMode string
}

func Load() (Config, error) {
	return LoadFrom(os.LookupEnv)
}

func LoadFrom(lookup func(string) (string, bool)) (Config, error) {
	cfg := Config{
		Environment:     valueOrDefault(lookup, "APP_ENV", "development"),
		ServerAddr:      valueOrDefault(lookup, "SERVER_ADDR", ":8080"),
		DatabaseHost:    valueOrDefault(lookup, "DB_HOST", "localhost"),
		DatabaseUser:    valueOrDefault(lookup, "DB_USER", "jobtrack"),
		DatabasePass:    valueOrDefault(lookup, "DB_PASSWORD", ""),
		DatabaseName:    valueOrDefault(lookup, "DB_NAME", "jobtrack"),
		DatabaseSSLMode: valueOrDefault(lookup, "DB_SSLMODE", "disable"),
	}

	portValue := valueOrDefault(lookup, "DB_PORT", "5432")
	port, err := strconv.Atoi(portValue)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("DB_PORT must be an integer from 1 to 65535")
	}
	cfg.DatabasePort = port

	if cfg.DatabasePass == "" {
		return Config{}, fmt.Errorf("DB_PASSWORD is required")
	}
	if cfg.ServerAddr == "" {
		return Config{}, fmt.Errorf("SERVER_ADDR must not be empty")
	}
	if cfg.DatabaseHost == "" || cfg.DatabaseUser == "" || cfg.DatabaseName == "" {
		return Config{}, fmt.Errorf("DB_HOST, DB_USER, and DB_NAME must not be empty")
	}

	return cfg, nil
}

func valueOrDefault(lookup func(string) (string, bool), key, fallback string) string {
	if value, ok := lookup(key); ok && value != "" {
		return value
	}
	return fallback
}
