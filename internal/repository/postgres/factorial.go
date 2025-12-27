package postgres

import (
	"context"
	"fmt"
	"mother-service/internal/domain/entity"
	"mother-service/internal/repository"

	"gorm.io/gorm"
)

type factorialRepository struct {
	db *gorm.DB
}

func NewFactorialRepository(db *gorm.DB) repository.FactorialRepository {
	return &factorialRepository{
		db: db,
	}
}

func (r *factorialRepository) Create(ctx context.Context, factorial *entity.Factorial) error {
	err := r.db.WithContext(ctx).Create(factorial).Error
	if err != nil {
		return fmt.Errorf("failed to create factorial record: %w", err)
	}

	return nil
}
