package usecase

import (
	"fmt"
	"mother-service/internal/domain/entity"
	"mother-service/internal/repository/mocks"
	"mother-service/pkg"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCalculate(t *testing.T) {
	tests := []struct {
		name   string
		input  uint64
		result uint64
		err    error
	}{
		{name: "test1", input: 0, result: 0, err: fmt.Errorf("%w, %w", pkg.ErrUnableToCalculateFactorial, pkg.ErrNumberTooSmall)},
		{name: "test2", input: 1, result: 1, err: nil},
		{name: "test3", input: 5, result: 120, err: nil},
		{name: "test4", input: 20, result: 2432902008176640000, err: nil},
		{name: "test5", input: 21, result: 0, err: fmt.Errorf("%w, %w", pkg.ErrUnableToCalculateFactorial, pkg.ErrNumberTooLarge)},
		{name: "test6", input: 100, result: 0, err: fmt.Errorf("%w, %w", pkg.ErrUnableToCalculateFactorial, pkg.ErrNumberTooLarge)},
		{name: "test7", input: 2, result: 2, err: nil},
	}

	factorialRepo := new(mocks.FactorialRepository)
	service := NewFactorialService(factorialRepo)

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			factorialRepo.On("Create", t.Context(), &entity.Factorial{Input: test.input, Output: test.result}).Return(test.err)

			result, err := service.CalculateAndSave(t.Context(), test.input)
			assert.Equal(t, test.result, result)
			if test.err != nil {
				assert.EqualError(t, test.err, err.Error())
			}
		})
	}
}
