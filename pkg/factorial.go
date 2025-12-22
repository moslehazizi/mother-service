package pkg

func CalculateFactorial(number uint) uint {
	return number * CalculateFactorial(number-1)
}