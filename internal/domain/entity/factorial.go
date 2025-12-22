package entity

import "gorm.io/gorm"

type Factorial struct {
	gorm.Model
	Input  int
	Output int
	// TODO
	// ServiceTestID
}
