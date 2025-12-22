package entity

import "gorm.io/gorm"

type Factorial struct {
	gorm.Model
	Input  uint
	Output uint
	// TODO
	// ServiceTestID
}
