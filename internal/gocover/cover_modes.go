package gocover

import "slices"

// CoverMode represents the coverage mode used by the Go test coverage tool.
type CoverMode string

// String returns the string representation of the [CoverMode].
func (m CoverMode) String() string {
	return string(m)
}

const (
	// CoverModeAtomic represents the atomic coverage mode.
	CoverModeAtomic CoverMode = "atomic"

	// CoverModeCount represents the count coverage mode.
	CoverModeCount CoverMode = "count"

	// CoverModeSet represents the set coverage mode.
	CoverModeSet CoverMode = "set"
)

var validCoverModes = []CoverMode{
	CoverModeAtomic,
	CoverModeCount,
	CoverModeSet,
}

// IsValidCoverMode checks if the given coverage mode is valid.
func IsValidCoverMode(coverMode CoverMode) bool {
	return slices.Contains(validCoverModes, coverMode)
}

// ValidCoverModes returns a slice of all valid coverage modes.
func ValidCoverModes() []CoverMode {
	return validCoverModes
}

// parseCoverMode validates and parses the coverage mode string.
func parseCoverMode(mode string) (CoverMode, error) {
	if !IsValidCoverMode(CoverMode(mode)) {
		return "", ErrInvalidMode
	}

	return CoverMode(mode), nil
}
