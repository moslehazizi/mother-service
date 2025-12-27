package jobs

import (
	"context"
	"errors"
	"fmt"
	"mother-service/internal/usecase/mocks"
	"mother-service/pkg"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
)

func TestRunCalculationConsumer(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*1)
	defer cancel()

	fact := new(mocks.FactorialService)
	j := NewCalculationConsumerJob(fact)
	fact.On("StoreFactorialResult", mock.Anything, []byte("sample")).Return(fmt.Errorf("%w: %w", pkg.ErrFailedToUnmarshalEventData, errors.New("unable to unmarshal")))

	j.RunCalculationConsumer(ctx)

	fact.AssertCalled(t, "StoreFactorialResult")

}
