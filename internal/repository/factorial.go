package repository

import (
	"context"
	"mother-service/internal/domain/entity"
)

type FactorialRepository interface {
	Create(ctx context.Context, factorial *entity.Factorial) error
}
