package pkg

import (
	"errors"
	"fmt"
)

var (
	ErrUnableToCalculateFactorial = errors.New("unable to calculate factorial")
	ErrNumberTooSmall             = errors.New("zero and negative numbers are not allowed")
	ErrNumberTooLarge             = fmt.Errorf("max allowed number is %d", MaxAllowed)
	InternalServerError           = errors.New("internal server error")
)

const MaxAllowed = 20

func CalculateFactorial(number uint64) (uint64, error) {
	if number < 1 {
		return 0, ErrNumberTooSmall
	}

	if number > MaxAllowed {
		return 0, ErrNumberTooLarge
	}

	if number < 2 {
		return 1, nil
	}

	fact, err := CalculateFactorial(number - 1)
	if err != nil {
		return 0, err
	}
	return number * fact, nil
}
