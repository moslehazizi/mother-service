package pkg

import (
	"math/big"

	"go.uber.org/zap"
)

const MaxAllowed = 20
const MaxAllowedBig = 100_000
const MinAllowed = 1

func CalculateFactorial(number uint64) (uint64, error) {
	if number < MinAllowed {
		zap.L().Warn("factorial calculation failed: number too small",
			zap.Uint64("number", number),
			zap.Uint64("min_allowed", MinAllowed),
		)

		return 0, ErrNumberTooSmall
	}

	if number > MaxAllowed {
		zap.L().Warn("factorial calculation failed: number too large",
			zap.Uint64("number", number),
			zap.Uint64("max_allowed", MaxAllowed),
		)

		return 0, ErrNumberTooLarge
	}

	if number <= MinAllowed {
		return 1, nil
	}

	fact, err := CalculateFactorial(number - 1)
	if err != nil {
		zap.L().Error("factorial calculation failed",
			zap.Error(err),
			zap.Uint64("number", number),
		)

		return 0, err
	}

	return number * fact, nil
}

func FactorialCalculatorWithBigInt(number *big.Int) (*big.Int, error) {
	numberStr := number.String()
	zap.L().Debug("starting factorial calculation with big.Int",
		zap.String("input", numberStr),
	)

	if number.Cmp(big.NewInt(1)) == -1 {
		zap.L().Warn("factorial calculation failed: number too small",
			zap.String("input", numberStr),
			zap.Int64("min_allowed", MinAllowed),
		)

		return big.NewInt(0), ErrNumberTooSmall
	}

	if number.Cmp(big.NewInt(MaxAllowedBig)) == 1 {
		zap.L().Warn("factorial calculation failed: number too large",
			zap.String("input", numberStr),
			zap.Int64("max_allowed", MaxAllowedBig),
		)

		return big.NewInt(0), ErrNumberTooLarge
	}

	result := big.NewInt(1)
	i := big.NewInt(1)
	for i.Cmp(number) < 0 {
		result.Mul(result, big.NewInt(0).Add(i, big.NewInt(1)))
		i.Add(i, big.NewInt(1))
	}

	zap.L().Debug("factorial calculation completed",
		zap.String("input", numberStr),
		zap.Int("output_length", len(result.String())),
	)

	return result, nil
}
