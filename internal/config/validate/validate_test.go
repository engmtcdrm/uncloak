package validate

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

// Tests for [CoverageThresholdError.Error] function.
func Test_CoverageThresholdError_Error(t *testing.T) {
	t.Run("should return correct error message", func(t *testing.T) {
		expected := "coverage is invalid"
		err := &CoverageThresholdError{Message: expected}
		require.EqualError(t, err, expected)
	})
}

// Tests for [CoverageThreshold] function.
func Test_CoverageThreshold(t *testing.T) {
	t.Run("should return no error when coverage threshold is valid", func(t *testing.T) {
		err := CoverageThreshold(80)
		require.NoError(t, err)
	})

	t.Run("should return error when coverage threshold is above 100", func(t *testing.T) {
		err := CoverageThreshold(120)
		require.Error(t, err)
	})

	t.Run("should return error when coverage threshold is negative", func(t *testing.T) {
		err := CoverageThreshold(-10)
		require.Error(t, err)
	})

	t.Run("should return error when coverage threshold is NaN", func(t *testing.T) {
		err := CoverageThreshold(math.NaN())
		require.Error(t, err)
	})
}
