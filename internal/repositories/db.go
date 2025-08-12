package repositories

import (
	"errors"
	"fmt"
	"time"

	"otp-auth-service/config"
	"otp-auth-service/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func validateConfig(cfg *config.Config) error {
	if cfg.DBHost == "" {
		return errors.New("DB_HOST is empty")
	}
	if cfg.DBPort == "" {
		return errors.New("DB_PORT is empty")
	}
	if cfg.DBUser == "" {
		return errors.New("DB_USER is empty")
	}
	if cfg.DBName == "" {
		return errors.New("DB_NAME is empty")
	}
	return nil
}

func InitPostgres(cfg *config.Config) (*gorm.DB, error) {
	if err := validateConfig(cfg); err != nil {
		return nil, fmt.Errorf("invalid database config: %w", err)
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}

	if err := db.AutoMigrate(&models.User{}); err != nil {
		return nil, fmt.Errorf("auto-migrate: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql db: %w", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return db, nil
}
