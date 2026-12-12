package styles

import pp "github.com/engmtcdrm/go-prettyprint"

const (
	CheckmarkChar   = "✓"
	CrossChar       = "✗"
	ExclamationChar = "!"
)

var (
	// [pp.Bold] and [Green] are applied to [CheckmarkChar].
	Checkmark = pp.Bold(Green(CheckmarkChar))

	// [pp.Bold] and [pp.Red] are applied to [CrossChar].
	Cross = pp.Bold(pp.Red(CrossChar))

	// [pp.Bold] and [pp.Yellow] are applied to [ExclamationChar].
	Exclamation = pp.Bold(pp.Yellow(ExclamationChar))
)
