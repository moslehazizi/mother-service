package postgres

import (
	"context"
	"fmt"
	"mother-service/internal/domain/entity"
	"mother-service/internal/repository"
	"mother-service/pkg/logger"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type factorialRepository struct {
	db *gorm.DB
}

func NewFactorialRepository(db *gorm.DB) repository.FactorialRepository {
	zap.L().Info("initializing factorial repository",
		zap.String(logger.FieldOperation, "initialize_repository"),
	)

	return &factorialRepository{
		db: db,
	}
}

func (r *factorialRepository) Create(ctx context.Context, factorial *entity.Factorial) error {
	logger.WithContext(ctx).Debug("creating factorial record",
		zap.String("input", factorial.Input),
		zap.String(logger.FieldOperation, "create_factorial"),
		zap.String(logger.FieldTable, "factorials"),
	)

	err := r.db.WithContext(ctx).Create(factorial).Error
	if err != nil {
		logger.WithContext(ctx).Error("failed to create factorial record",
			zap.Error(err),
			zap.String("input", factorial.Input),
			zap.String(logger.FieldOperation, "create_factorial"),
			zap.String(logger.FieldTable, "factorials"),
		)

		return fmt.Errorf("failed to create factorial record: %w", err)
	}

	logger.WithContext(ctx).Info("successfully created factorial record",
		zap.Uint("factorial_id", factorial.ID),
		zap.String("input", factorial.Input),
		zap.String(logger.FieldOperation, "create_factorial"),
		zap.String(logger.FieldTable, "factorials"),
	)

	return nil
}
