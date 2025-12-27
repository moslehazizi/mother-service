package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"
)

type KafkaMock struct {
	mock.Mock
}

func (kafkaMock *KafkaMock) SendEvent(ctx context.Context, payload []byte, topic string) error {
	args := kafkaMock.Called(ctx, payload, topic)

	return args.Error(0)
}

func (kafkaMock *KafkaMock) Consume(ctx context.Context, topic string, ch chan []byte) error {
	args := kafkaMock.Called(ctx, topic, ch)

	return args.Error(0)
}
