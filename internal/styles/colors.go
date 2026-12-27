package styles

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
	return pp.Fg24Bitf(97, 179, 79, format, a...)
}

// GreenBold returns the input text formatted with green color and bold style.
func GreenBold(a ...any) string {
	return pp.Format(fmt.Sprint(a...), Green, pp.Bold)
}

// MediumGreen returns the input text formatted with a medium green color.
func MediumGreen(a ...any) string {
	return pp.Fg24Bit(62, 139, 69, a...)
}

// DarkGreen returns the input text formatted with a dark green color.
func DarkGreen(a ...any) string {
	return pp.Fg24Bit(51, 87, 59, a...)
}

// RedBold returns the input text formatted with red color and bold style.
func RedBold(a ...any) string {
	return pp.Format(fmt.Sprint(a...), pp.Red, pp.Bold)
}

// YellowBold returns the input text formatted with yellow color and bold style.
func YellowBold(a ...any) string {
	return pp.Format(fmt.Sprint(a...), pp.Yellow, pp.Bold)
}
