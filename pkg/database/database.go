package database

import (
	"context"

	"gorm.io/gorm"
)

type Database interface {
	Ping() error
	Init() error
	Close() error
	WithContext(ctx context.Context) Database
	Begin() Database
	Commit() error
	Rollback() error
	Client() Database
	DBClient() *gorm.DB
}

type ContextKey string

func (c ContextKey) String() string {
	return string(c)
}

const (
	ContextKeyDBTx ContextKey = "tx"
)
