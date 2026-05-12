package ui

import "github.com/charmbracelet/lipgloss"

var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Underline(true)
	dimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	selectedStyle = lipgloss.NewStyle().Reverse(true)
	hintStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Italic(true)
	todayStyle    = lipgloss.NewStyle().Bold(true).Underline(true)
	errorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	entryNoMood   = lipgloss.NewStyle().Bold(true)
)

// moodStyle picks a foreground colour for a 1..5 mood. A nil pointer means
// "entry exists, mood unset" — bold but no colour.
func moodStyle(mood *int) lipgloss.Style {
	if mood == nil {
		return entryNoMood
	}
	var c string
	switch *mood {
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
