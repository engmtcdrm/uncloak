package gocover

import "slices"

// Mode represents the coverage mode used by the Go test coverage tool.
type Mode string

func (m Mode) String() string {
	return string(m)
}

const (
	// ModeAtomic represents the atomic coverage mode.
	ModeAtomic Mode = "atomic"

	// ModeCount represents the count coverage mode.
	ModeCount Mode = "count"

	// ModeSet represents the set coverage mode.
	ModeSet Mode = "set"
)

var validModes = []Mode{
	ModeAtomic,
	ModeCount,
	ModeSet,
}

// IsValidMode checks if the given mode is a valid coverage mode.
func IsValidMode(mode Mode) bool {
	return slices.Contains(validModes, mode)
}

// ValidModes returns a slice of all valid coverage modes.
func ValidModes() []Mode {
	return validModes
}

// parseMode validates and parses the coverage mode string.
func parseMode(mode string) (Mode, error) {
	if !IsValidMode(Mode(mode)) {
		return "", ErrInvalidMode
	}

	return Mode(mode), nil
}
