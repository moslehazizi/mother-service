package postgres

import (
	"context"
	"fmt"
	"log"
	"mother-service/internal/domain/entity"
	"mother-service/internal/repository"

	"gorm.io/gorm"
)

type factorialRepository struct {
	db *gorm.DB
}

func NewFactorialRepository(db *gorm.DB) repository.FactorialRepository {
	log.Println("initializing factorial repository")

	return &factorialRepository{
		db: db,
	}
}

func (r *factorialRepository) Create(ctx context.Context, factorial *entity.Factorial) error {
	log.Printf("creating factorial record with input: %s", factorial.Input)

	err := r.db.WithContext(ctx).Create(factorial).Error
	if err != nil {
		log.Printf("failed to create factorial record with input '%s': %v", factorial.Input, err)

		return fmt.Errorf("failed to create factorial record: %w", err)
	}

	log.Printf("successfully created factorial record with ID: %d, input: %s", factorial.ID, factorial.Input)

	return nil
}
