package portfolio

import tea "charm.land/bubbletea/v2"

type Model struct {
	selected int
	navbar   []string
}

func NewModel() Model {
	return Model{
		navbar: []string{
			"About Me",
			"Experience",
			"Projects",
			"Education",
			"Blog",
		},
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(tea.KeyPressMsg); ok {
		switch msg.String() {
		case "q":
			return m, tea.Quit

		case "j":
			if m.selected < len(m.navbar)-1 {
				m.selected++
			}

		case "k":
			if m.selected > 0 {
				m.selected--
			}
		}
	}

	return m, nil
}

func (m Model) View() tea.View {
	output := ""

	for i, item := range m.navbar {
		if i == m.selected {
			output += selectedStyle.Render("> " + item)
		} else {
			output += normalStyle.Render("  " + item)
		}
		output += "\n"
	}

	output += "\nPress j/k to move, q to quit.\n"

	return tea.NewView(
		boxStyle.Render(output),
	)

}
