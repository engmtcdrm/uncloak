package styles

import (
	"testing"

	"github.com/engmtcdrm/go-ansi/v2"
	"github.com/stretchr/testify/require"
)

// Tests for [LightGreen] function.
func Test_LightGreen(t *testing.T) {
	text := "Hello, World!"
	coloredText := LightGreen(text)
	expected := "\x1b[38;2;169;209;61mHello, World!" + ansi.ResetFg
	require.Equal(t, expected, coloredText)
}

// Tests for [Green] function.
func Test_Green(t *testing.T) {
	text := "Hello, World!"
	coloredText := Green(text)
	expected := "\x1b[38;2;97;179;79mHello, World!" + ansi.ResetFg
	require.Equal(t, expected, coloredText)
}

// Tests for [Greenf] function.
func Test_Greenf(t *testing.T) {
	text := "Hello, World!"
	coloredText := Greenf("%s", text)
	expected := "\x1b[38;2;97;179;79mHello, World!" + ansi.ResetFg
	require.Equal(t, expected, coloredText)
}

// Tests for [GreenBold] function.
func Test_GreenBold(t *testing.T) {
	text := "Hello, World!"
	coloredText := GreenBold(text)
	expected := "\x1b[38;2;97;179;79m" + ansi.Bold + "Hello, World!" + ansi.ResetIntensity + ansi.ResetFg
	require.Equal(t, expected, coloredText)
}

// Tests for [MediumGreen] function.
func Test_MediumGreen(t *testing.T) {
	text := "Hello, World!"
	coloredText := MediumGreen(text)
	expected := "\x1b[38;2;62;139;69mHello, World!" + ansi.ResetFg
	require.Equal(t, expected, coloredText)
}

// Tests for [DarkGreen] function.
func Test_DarkGreen(t *testing.T) {
	text := "Hello, World!"
	coloredText := DarkGreen(text)
	expected := "\x1b[38;2;51;87;59mHello, World!" + ansi.ResetFg
	require.Equal(t, expected, coloredText)
}

// Tests for [RedBold] function.
func Test_RedBold(t *testing.T) {
	text := "Hello, World!"
	coloredText := RedBold(text)
	expected := "\x1b[31m" + ansi.Bold + "Hello, World!" + ansi.ResetIntensity + ansi.ResetFg
	require.Equal(t, expected, coloredText)
}

// Tests for [YellowBold] function.
func Test_YellowBold(t *testing.T) {
	text := "Hello, World!"
	coloredText := YellowBold(text)
	expected := "\x1b[33m" + ansi.Bold + "Hello, World!" + ansi.ResetIntensity + ansi.ResetFg
	require.Equal(t, expected, coloredText)
}
