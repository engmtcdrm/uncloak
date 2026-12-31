package gocover

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Tests for [CoverMode.String] function.
func Test_CoverMode_String(t *testing.T) {
	t.Run("should return the string representation of the cover mode", func(t *testing.T) {
		mode := CoverModeAtomic
		expected := "atomic"
		require.Equal(t, expected, mode.String())
	})
}

// Tests for [IsValidCoverMode] function.
func Test_IsValidCoverMode(t *testing.T) {
	t.Run("should return true for valid cover modes", func(t *testing.T) {
		require.True(t, IsValidCoverMode(CoverModeAtomic))
		require.True(t, IsValidCoverMode(CoverModeCount))
		require.True(t, IsValidCoverMode(CoverModeSet))
	})

	t.Run("should return false for invalid cover modes", func(t *testing.T) {
		require.False(t, IsValidCoverMode(CoverMode("invalid")))
	})
}

// Tests for [ValidCoverModes] function.
func Test_ValidCoverModes(t *testing.T) {
	t.Run("should return all valid cover modes", func(t *testing.T) {
		expected := []CoverMode{CoverModeAtomic, CoverModeCount, CoverModeSet}
		require.Equal(t, expected, ValidCoverModes())
	})
}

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
