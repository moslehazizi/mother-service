package pkg

import (
	"errors"
)

var (
	ErrNumberTooLarge = errors.New("number is too large")
	ErrNumberTooSmall = errors.New("number is too small or less than zero")
)

func CalculateFactorial(number uint) (uint, error) {
	if number < 1 {
		return 0, ErrNumberTooSmall
	}

	if number > 20 {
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
