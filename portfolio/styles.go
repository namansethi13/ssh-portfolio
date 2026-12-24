package portfolio

import "charm.land/lipgloss/v2"

const maxPageWidth = 90

var (
	selectedStyle = lipgloss.NewStyle().
			Bold(true).
			Underline(true).
			UnderlineColor(colorGreen).
			Foreground(colorGreen)

	normalStyle = lipgloss.NewStyle()

	pageStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(1, 2)

	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(colorGreen)
	headingStyle = lipgloss.NewStyle().Bold(true)
	linkStyle    = lipgloss.NewStyle().Underline(true)
)
