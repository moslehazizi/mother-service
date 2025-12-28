package pkg

import (
	"math/big"
)

const MaxAllowed = 20
const MaxAllowedBig = 100_000
const MinAllowed = 1

func CalculateFactorial(number uint64) (uint64, error) {
	if number < MinAllowed {
		return 0, ErrNumberTooSmall
	}

	if number > MaxAllowed {
		return 0, ErrNumberTooLarge
	}

	if number <= MinAllowed {
		return 1, nil
	}

	fact, err := CalculateFactorial(number - 1)
	if err != nil {
		return 0, err
	}

	return number * fact, nil
}

func FactorialCalculatorWithBigInt(number *big.Int) (*big.Int, error) {
	if number.Cmp(big.NewInt(1)) == -1 {
		return big.NewInt(0), ErrNumberTooSmall
	}

	if number.Cmp(big.NewInt(MaxAllowedBig)) == 1 {
		return big.NewInt(0), ErrNumberTooLarge
	}

	result := big.NewInt(1)
	i := big.NewInt(1)
	for i.Cmp(number) >= 0 {
		result.Mul(result, big.NewInt(0).Add(i, big.NewInt(1)))

		i.Add(i, big.NewInt(1))
	}

	return result, nil
}
