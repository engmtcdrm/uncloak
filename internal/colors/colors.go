// Package colors provides utility functions for formatting text with different
// colors.
package colors

import (
	"fmt"

	pp "github.com/engmtcdrm/go-prettyprint/v2"
)

// LightGreen returns the input text formatted with a light green color.
func LightGreen(a ...any) string {
	return pp.Fg24Bit(169, 209, 61, a...)
}

// Green returns the input text formatted with a green color.
func Green(a ...any) string {
	return pp.Fg24Bit(97, 179, 79, a...)
}

// Greenf returns the input text formatted with a green color using the
// specified format.
func Greenf(format string, a ...any) string {
	return pp.Fg24Bit(97, 179, 79, fmt.Sprintf(format, a...))
}

// MediumGreen returns the input text formatted with a medium green color.
func MediumGreen(a ...any) string {
	return pp.Fg24Bit(62, 139, 69, a...)
}

// DarkGreen returns the input text formatted with a dark green color.
func DarkGreen(a ...any) string {
	return pp.Fg24Bit(51, 87, 59, a...)
}
