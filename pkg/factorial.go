package pkg

const MaxAllowed = 20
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
