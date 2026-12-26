package styles

import pp "github.com/engmtcdrm/go-prettyprint/v2"

const (
	// CheckmarkChar is the character used for checkmarks.
	CheckmarkChar = "✓"

	// CrossChar is the character used for crosses.
	CrossChar = "✗"

	// ExclamationChar is the character used for exclamations.
	ExclamationChar = "!"
)

var (
	// Checkmark is [pp.Bold] and [Green] are applied to [CheckmarkChar].
	Checkmark = pp.Format(CheckmarkChar, pp.Bold, pp.Green)

	// Cross is [pp.Bold] and [pp.Red] are applied to [CrossChar].
	Cross = pp.Format(CrossChar, pp.Bold, pp.Red)

	// Exclamation is [pp.Bold] and [pp.Yellow] are applied to [ExclamationChar].
	Exclamation = pp.Format(ExclamationChar, pp.Bold, pp.Yellow)
)
