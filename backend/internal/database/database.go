package database

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	"jobtrack/backend/internal/config"
	"jobtrack/backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(ctx context.Context, cfg config.Config) (*gorm.DB, error) {
	connectionURL := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.DatabaseUser, cfg.DatabasePass),
		Host:   net.JoinHostPort(cfg.DatabaseHost, strconv.Itoa(cfg.DatabasePort)),
		Path:   "/" + cfg.DatabaseName,
	}
	query := connectionURL.Query()
	query.Set("sslmode", cfg.DatabaseSSLMode)
	query.Set("timezone", "UTC")
	query.Set("connect_timeout", "5")
	connectionURL.RawQuery = query.Encode()

	db, err := gorm.Open(postgres.Open(connectionURL.String()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL connection: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get PostgreSQL connection pool: %w", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(pingCtx); err != nil {
		if closeErr := sqlDB.Close(); closeErr != nil {
			return nil, fmt.Errorf("ping PostgreSQL: %w (close connection pool: %v)", err, closeErr)
		}
		return nil, fmt.Errorf("ping PostgreSQL: %w", err)
	}

	return db, nil
}

func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&models.User{},
		&models.CV{},
		&models.Job{},
		&models.StatusHistory{},
		&models.Interview{},
		&models.Reminder{},
	); err != nil {
		return fmt.Errorf("migrate database schema: %w", err)
	}
	return nil
}
