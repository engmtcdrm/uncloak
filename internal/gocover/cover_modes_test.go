package gocover

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Tests for [parseMode] function.
func Test_parseMode(t *testing.T) {
	t.Run("should return the correct mode", func(t *testing.T) {
		expectedMode := CoverModeSet
		result, err := parseCoverMode(string(expectedMode))
		require.NoError(t, err)
		require.Equal(t, expectedMode, result)
	})

	t.Run("should return an error for an invalid mode", func(t *testing.T) {
		expectedMode := CoverMode("")
		result, err := parseCoverMode("invalid")
		require.Error(t, err)
		require.Equal(t, expectedMode, result)
	})
}
