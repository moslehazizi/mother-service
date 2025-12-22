package pkg

import (
	"testing"
)

func TestCalculateFactorial(t *testing.T) {
	t.Run("success case", func(t *testing.T) {
		number := uint(1)

		result := CalculateFactorial(number)

		if result != 1 {
			t.Fatalf("test failed")
		}
	})

	t.Run("success case 2", func(t *testing.T) {
		number := uint(5)

		result := CalculateFactorial(number)

		if result != 120 {
			t.Fatalf("test failed")
		}
	})
}
