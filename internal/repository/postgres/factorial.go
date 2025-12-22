package postgres

import (
	"context"
	"fmt"
	"mother-service/internal/domain/entity"

	"gorm.io/gorm"
)

type factorialRepository struct {
	db *gorm.DB
}

func (r *factorialRepository) Create(ctx context.Context, factorial *entity.Factorial) error {
	err := r.db.Create(factorial).Error
	if err != nil {
		return fmt.Errorf("failed to create factorial record: %w", err)
	}

	return nil
}
