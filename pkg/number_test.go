package pkg

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRandomNumberBetween(t *testing.T) {
	t.Run("returns min when min equals max", func(t *testing.T) {
		result := RandomNumberBetween(100, 100)

		assert.Equal(t, int64(100), result)
	})

	t.Run("returns min when min is greater than max", func(t *testing.T) {
		result := RandomNumberBetween(200, 100)

		assert.Equal(t, int64(200), result)
	})

	t.Run("returns number between min and max when min is less than max", func(t *testing.T) {
		min := int64(100)
		max := int64(200)

		// Run multiple times to ensure we get values in the range
		for i := 0; i < 100; i++ {
			result := RandomNumberBetween(min, max)

			assert.GreaterOrEqual(t, result, min, "Result should be >= min")
			assert.LessOrEqual(t, result, max, "Result should be <= max")
		}
	})

	t.Run("handles zero numbers", func(t *testing.T) {
		result := RandomNumberBetween(0, 0)

		assert.Equal(t, int64(0), result)
	})

	t.Run("handles very small numbers", func(t *testing.T) {
		min := int64(1)
		max := int64(10)

		result := RandomNumberBetween(min, max)

		assert.GreaterOrEqual(t, result, min)
		assert.LessOrEqual(t, result, max)
	})

	t.Run("handles large numbers", func(t *testing.T) {
		min := int64(1000) // 1 second in milliseconds
		max := int64(5000) // 5 seconds in milliseconds

		result := RandomNumberBetween(min, max)

		assert.GreaterOrEqual(t, result, min)
		assert.LessOrEqual(t, result, max)
	})

	t.Run("works with millisecond conversion", func(t *testing.T) {
		minMs := int64(100) // 100ms
		maxMs := int64(200) // 200ms

		resultMs := RandomNumberBetween(minMs, maxMs)
		resultDuration := time.Duration(resultMs) * time.Millisecond

		minDuration := time.Duration(minMs) * time.Millisecond
		maxDuration := time.Duration(maxMs) * time.Millisecond

		assert.GreaterOrEqual(t, resultDuration, minDuration)
		assert.LessOrEqual(t, resultDuration, maxDuration)
	})
}
