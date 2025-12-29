package pkg

import (
	"log"
	"math/big"
)

const MaxAllowed = 20
const MaxAllowedBig = 100_000
const MinAllowed = 1

func CalculateFactorial(number uint64) (uint64, error) {
	if number < MinAllowed {
		log.Printf("factorial calculation failed: number %d is too small (minimum: %d)", number, MinAllowed)

		return 0, ErrNumberTooSmall
	}

	if number > MaxAllowed {
		log.Printf("factorial calculation failed: number %d is too large (maximum: %d)", number, MaxAllowed)

		return 0, ErrNumberTooLarge
	}

	if number <= MinAllowed {
		return 1, nil
	}

	fact, err := CalculateFactorial(number - 1)
	if err != nil {
		log.Printf("factorial calculation failed for %d: %v", number, err)

		return 0, err
	}

	return number * fact, nil
}

func FactorialCalculatorWithBigInt(number *big.Int) (*big.Int, error) {
	numberStr := number.String()
	log.Printf("starting factorial calculation with big.Int for input: %s", numberStr)

	if number.Cmp(big.NewInt(1)) == -1 {
		log.Printf("factorial calculation failed: number %s is too small (minimum: %d)", numberStr, MinAllowed)

		return big.NewInt(0), ErrNumberTooSmall
	}

	if number.Cmp(big.NewInt(MaxAllowedBig)) == 1 {
		log.Printf("factorial calculation failed: number %s is too large (maximum: %d)", numberStr, MaxAllowedBig)

		return big.NewInt(0), ErrNumberTooLarge
	}

	result := big.NewInt(1)
	i := big.NewInt(1)
	for i.Cmp(number) < 0 {
		result.Mul(result, big.NewInt(0).Add(i, big.NewInt(1)))
		i.Add(i, big.NewInt(1))
	}

	log.Printf("factorial calculation completed for input: %s", numberStr)

	return result, nil
}
