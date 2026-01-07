package pkg

import (
	"crypto/rand"
	"math/big"
)

// RandomNumberBetween generates a random number between minVal and maxVal (inclusive)
// The numbers represent milliseconds.
func RandomNumberBetween(minVal, maxVal int64) int64 {
	if minVal >= maxVal {
		return minVal
	}

	rangeNs := maxVal - minVal + 1

	randomInt, err := rand.Int(rand.Reader, big.NewInt(rangeNs))
	if err != nil {
		// Fallback to minVal if random generation fails
		return minVal
	}

	return randomInt.Int64() + minVal
}
