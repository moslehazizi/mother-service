package postgres

import (
	"context"
	"fmt"
	"mother-service/config"
	"time"

	"gocloud.dev/postgres"
	"gorm.io/gorm"
)

type Connection struct {
	*gorm.DB
}

type IConnection interface {
	OpenConnection(ctx context.Context, cfg config.Postgres) (*gorm.DB, error)
}

// func NewConnection() IConnection {
// 	return &Connection{}
// }

func OpenConnection(ctx context.Context, cfg config.Postgres) (*gorm.DB, error) {
	dsn := fmt.Sprintf("postgresql://%s:%s@%s:%s/%s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// Connection pool settings
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConnection) // max open connections
	sqlDB.SetMaxIdleConns(10)                    // max idle connections
	sqlDB.SetConnMaxLifetime(time.Hour)          // recycle connections
	sqlDB.SetConnMaxIdleTime(30 * time.Minute)

	return db, nil
}
