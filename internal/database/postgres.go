package database

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/roxasz/ilits/internal/book"
	"github.com/roxasz/ilits/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)


func NewPostgresConnection(ctx context.Context, cfg config.DatabaseConfig) (*gorm.DB, error) {
	gormCfg := &gorm.Config{
		PrepareStmt:            true,
		SkipDefaultTransaction: true,
		Logger:                 logger.Default.LogMode(determineLogLevel(cfg)),
		NamingStrategy:         schema.NamingStrategy{SingularTable: true},
	}

	dialector := postgres.Open(cfg.DSN())

	db, err := gorm.Open(dialector, gormCfg)
	if err != nil {
		return nil, fmt.Errorf("open gorm connection: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("extract sql db: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	dialCtx, cancel := context.WithTimeout(ctx, cfg.DialTimeout)
	defer cancel()

	if err := ping(dialCtx, sqlDB); err != nil {
		return nil, err
	}

	return db, nil
}


func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&book.Book{})
}

func determineLogLevel(cfg config.DatabaseConfig) logger.LogLevel {
	if cfg.MaxOpenConns == 0 {
		return logger.Silent
	}
	return logger.Warn
}

func ping(ctx context.Context, db *sql.DB) error {
	done := make(chan error, 1)
	go func() {
		done <- db.Ping()
	}()

	select {
	case <-ctx.Done():
		return fmt.Errorf("database ping timeout: %w", ctx.Err())
	case err := <-done:
		if err != nil {
			return fmt.Errorf("database ping failed: %w", err)
		}
		return nil
	}
}


func Close(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("extract sql db: %w", err)
	}
	return sqlDB.Close()
}
