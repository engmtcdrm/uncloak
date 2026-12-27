package styles

import (
	"fmt"

	pp "github.com/engmtcdrm/go-prettyprint/v2"
)

const (
	// CheckmarkChar is the character used for checkmarks.
	CheckmarkChar = "✓"

	// CrossChar is the character used for crosses.
	CrossChar = "✗"

	// ExclamationChar is the character used for exclamations.
	ExclamationChar = "!"
)

var (
	// Checkmark is [CheckmarkChar] formatted with [GreenBold].
	Checkmark = GreenBold(CheckmarkChar)

	// Cross is [CrossChar] formatted with [RedBold].
	Cross = RedBold(CrossChar)

	// Exclamation is [ExclamationChar] formatted with [YellowBold].
	Exclamation = YellowBold(ExclamationChar)
)

// DimBold returns the input text formatted with dim and bold styles.
func DimBold(a ...any) string {
	return pp.Format(fmt.Sprint(a...), pp.Dim, pp.Bold)
}
