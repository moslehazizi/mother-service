package pkg

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCalculateFactorial(t *testing.T) {
	tests := []struct {
		name   string
		input  uint64
		result uint64
		err    any
	}{
		{name: "test1", input: 1, result: 1, err: nil},
		{name: "test2", input: 5, result: 120, err: nil},
		{name: "test3", input: 20, result: 2432902008176640000, err: nil},
		{name: "test4", input: 21, result: 0, err: ErrNumberTooLarge},
		{name: "test5", input: 0, result: 0, err: ErrNumberTooSmall},
		{name: "test6", input: 1, result: 1, err: nil},
		{name: "test7", input: 100, result: 0, err: ErrNumberTooLarge},
		{name: "test8", input: 2, result: 2, err: nil},
	}

	for _, test := range tests {
		t.Run(fmt.Sprintf("input=%d", test.input), func(t *testing.T) {
			result, err := CalculateFactorial(test.input)
			assert.Equal(t, test.result, result)
			assert.Equal(t, test.err, err)
		})
	}
}
