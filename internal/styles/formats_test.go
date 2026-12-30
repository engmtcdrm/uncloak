package styles

import (
	"testing"

	"github.com/engmtcdrm/go-ansi/v2"
	"github.com/stretchr/testify/require"
)

// Tests for [Checkmark] variable.
func Test_Checkmark(t *testing.T) {
	expected := "\x1b[38;2;97;179;79m" + ansi.Bold + CheckmarkChar + ansi.ResetIntensity + ansi.ResetFg
	require.Equal(t, expected, Checkmark)
}

// Tests for [Cross] variable.
func Test_Cross(t *testing.T) {
	expected := ansi.Red + ansi.Bold + CrossChar + ansi.ResetIntensity + ansi.ResetFg
	require.Equal(t, expected, Cross)
}

// Tests for [Exclamation] variable.
func Test_Exclamation(t *testing.T) {
	expected := ansi.Yellow + ansi.Bold + ExclamationChar + ansi.ResetIntensity + ansi.ResetFg
	require.Equal(t, expected, Exclamation)
}

// Tests for [DimBold] function.
func Test_DimBold(t *testing.T) {
	expected := ansi.Dim + ansi.Bold + "test" + ansi.ResetIntensity
	require.Equal(t, expected, DimBold("test"))
}
