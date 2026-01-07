package pkg

import (
	"math"
	"testing"
)

func TestRateDecision(t *testing.T) {
	successCount := 0.0
	iteration := 100000
	rate := 7.0
	tolerance := 1.0
	for range iteration {
		ok := RateDecision(rate)
		if ok {
			successCount++
		}
	}

	calcRate := 100 * float64(successCount) / float64(iteration)
	if math.Abs(float64(rate)-calcRate) > tolerance {
		t.Errorf("Expected success rate to be within 5%% of %f%%, got %.2f%%", rate, calcRate)
	}
	t.Logf("Success rate: %.2f%%\n", calcRate)
}
