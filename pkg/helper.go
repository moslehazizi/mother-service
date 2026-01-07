package pkg

import (
	"crypto/rand"
	"math/big"
)

const (
	Min = 1
	Max = 100
)

func RateDecision(rate float64) bool {
	randomInt, err := rand.Int(rand.Reader, big.NewInt(int64(Max-Min+1)))
	if err != nil {
		return false
	}
	randomValue := float64(randomInt.Int64()) + float64(Min)

	return randomValue <= rate
}
