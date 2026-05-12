package ui

import "github.com/charmbracelet/lipgloss"

var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Underline(true)
	dimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	selectedStyle = lipgloss.NewStyle().Reverse(true)
	hintStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Italic(true)
	todayStyle    = lipgloss.NewStyle().Bold(true).Underline(true)
	errorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	boldStyle     = lipgloss.NewStyle().Bold(true)
)

// scaleStyle picks a foreground colour for a 1..5 mood/health value.
// A nil pointer means "entry exists, value unset" — bold but no colour.
func scaleStyle(v *int) lipgloss.Style {
	if v == nil {
		return boldStyle
	}
	var c string
	switch *v {
	case 1:
		c = "196" // red
	case 2:
		c = "208" // orange
	case 3:
		c = "229" // pale yellow
	case 4:
		c = "118" // light green
	case 5:
		c = "46" // bright green
	default:
		c = "255"
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(c)).Bold(true)
}
