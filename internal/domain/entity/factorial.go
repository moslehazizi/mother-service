package entity

import (
	"math/big"
	"os"

	"gorm.io/gorm"
)

type Factorial struct {
	gorm.Model
	EventID string `gorm:"uniqueIndex;not null"`
	Input   string
	Output  string
}

type FactorialEvent struct {
	EventID string   `json:"event_id"`
	Input   *big.Int `json:"input"`
	Output  *big.Int `json:"output"`
}

type LiveFeedEvent struct {
	ServiceId            string `json:"service_id"`
	TestServiceId        string `json:"test_service_id"`
	StartTransactionTime int64  `json:"start_transaction_time"` // in milliseconds
	Input                string `json:"input"`
	Message              string `json:"message"`
	HttpStatusCode       int    `json:"http_status_code"`
	TransactionDuration  int64  `json:"transaction_duration"` // in milliseconds
}

func (f Factorial) TableName() string {
	return os.Getenv("POSTGRES_TABLE")
}
