package cmd

import (
	"context"
	"fmt"
	"mother-service/config"
	"mother-service/internal/domain/entity"
	"mother-service/pkg/database"
	psql "mother-service/pkg/database/postgres"

	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

const (
	DefaultDatabaseName = "postgres"
)

// ensureDatabaseAndTable checks if the database and table exist, and creates them if they don't.
func ensureDatabaseAndTable(ctx context.Context, cfg *config.Config) error {
	zap.L().Info("checking database and table existence")

	// Step 1: Ensure database exists
	if err := ensureDatabase(ctx, cfg); err != nil {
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

func initDatabase(cfg *config.Config, database string) (database.Database, error) {
	db, err := psql.New(&psql.DatabaseConfig{
		Host:               cfg.Postgres.Host,
		Port:               cfg.Postgres.Port,
		User:               cfg.Postgres.User,
		Password:           cfg.Postgres.Password,
		Database:           database,
		MaxOpenConnections: cfg.Postgres.MaxOpenConnection,
		LogLevel:           psql.Silent,
	})
	if err != nil {
		zap.L().Error("failed to connect to postgres", zap.Error(err))

		return nil, fmt.Errorf("could not connect to postgres: %w", err)
	}

	err = db.Init()
	if err != nil {
		zap.L().Error("failed to initialize database connection", zap.Error(err))

		return nil, fmt.Errorf("failed to initialize database connection: %w", err)
	}

	err = db.Ping()
	if err != nil {
		zap.L().Error("failed to ping postgres database", zap.Error(err))

		return nil, fmt.Errorf("failed to ping postgres database: %w", err)
	}

	return db, nil
}

// ensureDatabase connects to the default 'postgres' database and creates the target database if it doesn't exist.
func ensureDatabase(ctx context.Context, cfg *config.Config) error {
	// Connect to the default 'postgres' database
	db, err := initDatabase(cfg, DefaultDatabaseName)
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			zap.L().Error("failed to close database connection", zap.Error(err))
		}
	}()

	// Check if database exists
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)"
	err = psql.QueryBuilder(ctx, db).WithContext(ctx).Raw(query, cfg.Postgres.Database).Scan(&exists).Error
	if err != nil {
		return fmt.Errorf("failed to check if database exists: %w", err)
	}

	if exists {
		zap.L().Info("database already exists", zap.String("database", cfg.Postgres.Database))

		return nil
	}

	// Create database
	createDBQuery := fmt.Sprintf("CREATE DATABASE \"%s\"", cfg.Postgres.Database)
	err = psql.QueryBuilder(ctx, db).WithContext(ctx).Exec(createDBQuery).Error
	if err != nil {
		return fmt.Errorf("failed to create database: %w", err)
	}

	zap.L().Info("database created successfully", zap.String("database", cfg.Postgres.Database))

	return nil
}

// ensureTable connects to the target database and creates the table if it doesn't exist using GORM.
func ensureTable(ctx context.Context, cfg *config.Config) error {
	// Connect to the target database
	db, err := initDatabase(cfg, cfg.Postgres.Database)
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			zap.L().Error("failed to close database connection", zap.Error(err))
		}
	}()

	// Check if table exists
	var tableExists bool
	query := `
		SELECT EXISTS (
			SELECT FROM information_schema.tables 
			WHERE table_schema = 'public' 
			AND table_name = $1
		)
	`
	// err = sqlDB.QueryRow(query, cfg.Postgres.Table).Scan(&tableExists)
	err = psql.QueryBuilder(ctx, db).WithContext(ctx).Raw(query, cfg.Postgres.Table).Scan(&tableExists).Error
	if err != nil {
		return fmt.Errorf("failed to check if table exists: %w", err)
	}

	if tableExists {
		zap.L().Info("table already exists", zap.String("table", cfg.Postgres.Table))

		return nil
	}

	// Create table using GORM AutoMigrate with custom table name
	err = db.DBClient().Table(cfg.Postgres.Table).AutoMigrate(&entity.Factorial{})
	if err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}

	zap.L().Info("table created successfully", zap.String("table", cfg.Postgres.Table))

	return nil
}
