package ui

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	// Colors
	ColorCyan    = lipgloss.Color("6")
	ColorGreen   = lipgloss.Color("2")
	ColorYellow  = lipgloss.Color("3")
	ColorRed     = lipgloss.Color("1")
	ColorDim     = lipgloss.Color("8")

	// Styles
	TitleStyle = lipgloss.NewStyle().
			Background(ColorCyan).
			Foreground(lipgloss.Color("0")).
			Padding(0, 1)

	SuccessStyle = lipgloss.NewStyle().
			Foreground(ColorGreen)

	WarningStyle = lipgloss.NewStyle().
			Foreground(ColorYellow)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(ColorRed)

	DimStyle = lipgloss.NewStyle().
			Foreground(ColorDim)

	BoldStyle = lipgloss.NewStyle().
			Bold(true)

	// Icons
	IconSuccess = SuccessStyle.Render("✓")
	IconError   = ErrorStyle.Render("✗")
	IconArrow   = DimStyle.Render("→")
)

// Cyan returns text styled in cyan.
func Cyan(s string) string {
	return lipgloss.NewStyle().Foreground(ColorCyan).Render(s)
}

// Green returns text styled in green.
func Green(s string) string {
	return SuccessStyle.Render(s)
}

// Yellow returns text styled in yellow.
func Yellow(s string) string {
	return WarningStyle.Render(s)
}

// Red returns text styled in red.
func Red(s string) string {
	return ErrorStyle.Render(s)
}

// Dim returns text styled in dim.
func Dim(s string) string {
	return DimStyle.Render(s)
}

// Bold returns text styled in bold.
func Bold(s string) string {
	return BoldStyle.Render(s)
}

// Title returns text styled as a title.
func Title(s string) string {
	return TitleStyle.Render(s)
}
