package styles

import pp "github.com/engmtcdrm/go-prettyprint"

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
	Checkmark = pp.Bold(Green(CheckmarkChar))

	// Cross is [pp.Bold] and [pp.Red] are applied to [CrossChar].
	Cross = pp.Bold(pp.Red(CrossChar))

	// Exclamation is [pp.Bold] and [pp.Yellow] are applied to [ExclamationChar].
	Exclamation = pp.Bold(pp.Yellow(ExclamationChar))
)
