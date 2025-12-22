package pkg

import (
	"fmt"
	"testing"
)

func TestCalculateFactorial(t *testing.T) {
	tests := []struct {
		testName string
		number   uint
		result   uint
		err      any
	}{
		{
			number:   1,
			testName: "test1",
			result:   1,
			err:      nil,
		}, {
			number:   5,
			testName: "test2",
			result:   120,
			err:      nil,
		}, {
			number:   20,
			testName: "test3",
			result:   2432902008176640000,
			err:      nil,
		}, {
			number:   21,
			testName: "test4",
			result:   0,
			err:      ErrNumberTooLarge,
		}, {
			number:   0,
			testName: "test5",
			result:   0,
			err:      ErrNumberTooSmall,
		}, {
			number:   1,
			testName: "test6",
			result:   1,
			err:      nil,
		}, {
			number:   100,
			testName: "test7",
			result:   0,
			err:      ErrNumberTooLarge,
		},
	}

	for _, test := range tests {
		t.Run(fmt.Sprintf("number=%d", test.number), func(t *testing.T) {
			result, err := CalculateFactorial(test.number)
			if result != test.result || err != test.err {
				t.Fatalf("test failed -- result %d, error %v", result, err)
			}
		})
	}
}
