package postgres

import (
	"context"
	"fmt"
	"mother-service/config"
	"mother-service/pkg/logger"
	"net"
	"slices"
	"strconv"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"

	"gorm.io/gorm"
)

func OpenConnection(ctx context.Context, cfg config.Postgres) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"postgresql://%s:%s@%s/%s?sslmode=%s",
		cfg.User,
		cfg.Password,
		net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		cfg.Database,
		cfg.SSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open gorm postgres connection: %w", err)
	}

	err = checkTable(ctx, db, cfg.Table)
	if err != nil {
		return nil, fmt.Errorf("check table: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get underlying sql.DB from gorm: %w", err)
	}

	// Connection pool settings
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConnection)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConnections)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	return db, nil
}

func checkTable(ctx context.Context, db *gorm.DB, table string) error {
	logger.WithContext(ctx).Info("check for table exsistance", zap.String("table_name", table))
	tables, err := db.Migrator().GetTables()
	if err != nil {
		logger.WithContext(ctx).Error("faile to check table existence", zap.String("table_name", table), zap.Error(err))

		return fmt.Errorf("check table existence: %w", err)
	}

	if !slices.Contains(tables, table) {
		logger.WithContext(ctx).Info("table not exist", zap.String("table_name", table))

		sql := fmt.Sprintf(`
		CREATE TABLE "%s"(
    	id         bigserial primary key,
    	created_at timestamp with time zone,
    	updated_at timestamp with time zone,
    	deleted_at timestamp with time zone,
    	input      text not null,
    	output     text not null) 
		`, table)

		err := db.Exec(sql).Error
		if err != nil {
			logger.WithContext(ctx).Error("faile to create table", zap.String("table_name", table), zap.Error(err))

			return fmt.Errorf("create table: %w", err)
		}
		logger.WithContext(ctx).Info("table created", zap.String("table_name", table))
	}

	return nil
}
