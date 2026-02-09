package cmd

import (
	"context"
	"database/sql"
	"fmt"
	"mother-service/config"
	"mother-service/internal/domain/entity"
	"time"

	_ "github.com/lib/pq"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ensureDatabaseAndTable checks if the database and table exist, and creates them if they don't.
func ensureDatabaseAndTable(ctx context.Context, cfg *config.Config) error {
	zap.L().Info("checking database and table existence")

	// Step 1: Ensure database exists
	if err := ensureDatabase(cfg); err != nil {
		return fmt.Errorf("failed to ensure database exists: %w", err)
	}

	// Step 2: Ensure table exists
	if err := ensureTable(ctx, cfg); err != nil {
		return fmt.Errorf("failed to ensure table exists: %w", err)
	}

	zap.L().Info("database and table verification completed successfully",
		zap.String("database", cfg.Postgres.Database),
		zap.String("table", cfg.Postgres.Table),
	)

	return nil
}

// ensureDatabase connects to the default 'postgres' database and creates the target database if it doesn't exist.
func ensureDatabase(cfg *config.Config) error {
	// Connect to the default 'postgres' database
	connStr := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=postgres sslmode=%s",
		cfg.Postgres.Host,
		cfg.Postgres.Port,
		cfg.Postgres.User,
		cfg.Postgres.Password,
		cfg.Postgres.SSLMode,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return fmt.Errorf("failed to connect to postgres database: %w", err)
	}
	defer db.Close()

	// Set connection pool settings
	db.SetMaxOpenConns(int(cfg.Postgres.MaxOpenConnection))
	db.SetMaxIdleConns(int(cfg.Postgres.MaxIdleConnections))
	db.SetConnMaxLifetime(cfg.Postgres.ConnMaxLifetime)

	// Ping to verify connection
	if err := db.Ping(); err != nil {
		return fmt.Errorf("failed to ping postgres database: %w", err)
	}

	// Check if database exists
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)"
	err = db.QueryRow(query, cfg.Postgres.Database).Scan(&exists)
	if err != nil {
		return fmt.Errorf("failed to check if database exists: %w", err)
	}

	if exists {
		zap.L().Info("database already exists", zap.String("database", cfg.Postgres.Database))
		return nil
	}

	// Create database
	createDBQuery := fmt.Sprintf("CREATE DATABASE \"%s\"", cfg.Postgres.Database)
	_, err = db.Exec(createDBQuery)
	if err != nil {
		return fmt.Errorf("failed to create database: %w", err)
	}

	zap.L().Info("database created successfully", zap.String("database", cfg.Postgres.Database))
	return nil
}

// ensureTable connects to the target database and creates the table if it doesn't exist using GORM.
func ensureTable(ctx context.Context, cfg *config.Config) error {
	// Connect to the target database
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Postgres.Host,
		cfg.Postgres.Port,
		cfg.Postgres.User,
		cfg.Postgres.Password,
		cfg.Postgres.Database,
		cfg.Postgres.SSLMode,
	)

	// Configure GORM logger to use zap
	gormLogger := logger.New(
		&zapGormLogger{},
		logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}
	defer sqlDB.Close()

	// Configure connection pool
	sqlDB.SetMaxOpenConns(int(cfg.Postgres.MaxOpenConnection))
	sqlDB.SetMaxIdleConns(int(cfg.Postgres.MaxIdleConnections))
	sqlDB.SetConnMaxLifetime(cfg.Postgres.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(cfg.Postgres.ConnMaxIdleTime)

	// Check if table exists
	var tableExists bool
	query := `
		SELECT EXISTS (
			SELECT FROM information_schema.tables 
			WHERE table_schema = 'public' 
			AND table_name = $1
		)
	`
	err = sqlDB.QueryRow(query, cfg.Postgres.Table).Scan(&tableExists)
	if err != nil {
		return fmt.Errorf("failed to check if table exists: %w", err)
	}

	if tableExists {
		zap.L().Info("table already exists", zap.String("table", cfg.Postgres.Table))
		return nil
	}

	// Create table using GORM AutoMigrate with custom table name
	err = db.Table(cfg.Postgres.Table).AutoMigrate(&entity.Factorial{})
	if err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}

	zap.L().Info("table created successfully", zap.String("table", cfg.Postgres.Table))
	return nil
}

// zapGormLogger is a custom logger that adapts zap.Logger to gorm.logger.Writer interface.
type zapGormLogger struct{}

// Printf implements the gorm logger.Writer interface.
func (z *zapGormLogger) Printf(format string, args ...interface{}) {
	zap.L().Sugar().Infof(format, args...)
}
