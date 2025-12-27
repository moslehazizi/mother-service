package entity

import "gorm.io/gorm"

type Factorial struct {
	gorm.Model
	Input  uint64
	Output uint64
}

type FactorialEvent struct {
	Input  uint64 `json:"input"`
	Output uint64 `json:"output"`
}
