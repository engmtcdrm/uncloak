package validate

import (
	"fmt"
	"math"
)

// CoverageThresholdError represents an error related to the coverage threshold
// validation.
type CoverageThresholdError struct {
	Message string
}

// Error implements the error interface for [CoverageThresholdError].
func (e *CoverageThresholdError) Error() string {
	return e.Message
}

// CoverageThreshold validates the coverage threshold value. It returns a
// [CoverageThresholdError] if the value is not between 0 and 100 or if it is
// NaN.
func CoverageThreshold(value float64) error {
	if value < 0.0 || value > 100.0 {
		message := fmt.Sprintf("must be between 0 and 100, got %v", value)
		return &CoverageThresholdError{Message: message}
	}

	if math.IsNaN(value) {
		return &CoverageThresholdError{Message: "must not be NaN"}
	}

	return nil
}
