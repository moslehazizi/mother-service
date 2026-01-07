package entity

import (
	"math/big"

	"gorm.io/gorm"
)

type Factorial struct {
	gorm.Model
	Input  string
	Output string
}

type FactorialEvent struct {
	Input  *big.Int `json:"input"`
	Output *big.Int `json:"output"`
}

type LiveFeedEvent struct {
	StartTransactionTime int64    `json:"start_transaction_time"` // in milliseconds
	Input                *big.Int `json:"input"`
	Output               *big.Int `json:"output"`
	TransactionDuration  int64    `json:"transaction_duration"` // in milliseconds
}
