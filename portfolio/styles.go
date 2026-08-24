package portfolio

import "charm.land/lipgloss/v2"

var (
	selectedStyle = lipgloss.NewStyle().
			Bold(true).
			Underline(true).
			UnderlineColor(colorGreen).
			Foreground(colorGreen)

	normalStyle = lipgloss.NewStyle()

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(1, 10)
)
