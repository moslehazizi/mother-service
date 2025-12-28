package pkg

import (
	"errors"
	"fmt"
)

var (
	ErrUnableToCalculateFactorial = errors.New("unable to calculate factorial")
	ErrNumberTooSmall             = errors.New("zero and negative numbers are not allowed")
	ErrNumberTooLarge             = fmt.Errorf("max allowed number is %d", MaxAllowed)
	ErrInternalServerError        = errors.New("internal server error")
	ErrFailedToSendEventData      = errors.New("failed to send event data")
	ErrFailedToConsumeData        = errors.New("failed to consume data")
	ErrFailedToUnmarshalEventData = errors.New("failed to unmarshal factorial event")
	ErrFailedToLoadConfig         = errors.New("failed to load config from env")
)
