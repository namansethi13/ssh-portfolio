package portfolio

import (
	"log"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"ssh-portfolio/api"
)

// page is one screen. It shows either a list of items to open or some text.
type page struct {
	title   string
	load    func() (content, error)
	loading bool
	loaded  bool
	err     error

	content  content
	selected int // selected item, for lists
	scroll   int // first visible line, for text
}

type content struct {
	items []item
	text  func(width int) string
}

type item struct {
	label string
	open  func() *page
}

// loadedMsg is delivered to the page that asked for it, which may no longer
// be on screen.
type loadedMsg struct {
	page    *page
	content content
	err     error
}

// tab is a section in the top navigation. Its pages are a stack: the first is
// the section itself, the last is on screen.
type tab struct {
	pages []*page
}

type Model struct {
	tabs   []*tab
	active int // index of the tab on screen
	width  int
	height int
}

func NewModel(client *api.Client) Model {
	var tabs []*tab
	for _, p := range sections(client) {
		tabs = append(tabs, &tab{pages: []*page{p}})
	}
	return Model{
		tabs:   tabs,
		width:  80,
		height: 24,
	}
}

func (m Model) Init() tea.Cmd {
	return m.current().startLoading()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.scrollBy(0)

	case loadedMsg:
		if msg.err != nil {
			log.Printf("loading %q: %v", msg.page.title, msg.err)
		}
		msg.page.loading = false
		msg.page.loaded = msg.err == nil
		msg.page.content = msg.content
		msg.page.err = msg.err
		m.scrollBy(0)

	case tea.KeyPressMsg:
		return m.handleKey(msg.String())
	}

	return m, nil
}

func (m Model) handleKey(key string) (tea.Model, tea.Cmd) {
	t := m.tabs[m.active]
	p := m.current()

	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "h", "left":
		return m.switchTab(-1)

	case "l", "right":
		return m.switchTab(1)

	case "j", "down":
		m.move(1)

	case "k", "up":
		m.move(-1)

	case "enter":
		if len(p.content.items) > 0 {
			next := p.content.items[p.selected].open()
			t.pages = append(t.pages, next)
			return m, next.startLoading()
		}

	case "esc":
		if len(t.pages) > 1 {
			t.pages = t.pages[:len(t.pages)-1]
			m.scrollBy(0)
		}

	case "r":
		if p.err != nil {
			return m, p.startLoading()
		}
	}

	return m, nil
}

// switchTab moves along the top navigation. Tabs load on the first visit and
// keep their state afterwards.
func (m Model) switchTab(delta int) (tea.Model, tea.Cmd) {
	m.active = clamp(m.active+delta, 0, len(m.tabs)-1)
	m.scrollBy(0)

	p := m.current()
	if p.loaded || p.loading {
		return m, nil
	}
	return m, p.startLoading()
}

func (p *page) startLoading() tea.Cmd {
	p.loading, p.err = true, nil
	return func() tea.Msg {
		c, err := p.load()
		return loadedMsg{page: p, content: c, err: err}
	}
}

func (m Model) current() *page {
	pages := m.tabs[m.active].pages
	return pages[len(pages)-1]
}

// move changes the selection on lists and scrolls text.
func (m Model) move(delta int) {
	p := m.current()
	if n := len(p.content.items); n > 0 {
		p.selected = clamp(p.selected+delta, 0, n-1)
		return
	}
	m.scrollBy(delta)
}

func (m Model) scrollBy(delta int) {
	p := m.current()
	p.scroll = clamp(p.scroll+delta, 0, len(m.bodyLines())-m.bodyHeight())
}

func (m Model) bodyWidth() int {
	return max(min(m.width, maxPageWidth)-pageStyle.GetHorizontalFrameSize(), 1)
}

// bodyHeight is the space left inside the border, after the navigation and the help line.
func (m Model) bodyHeight() int {
	return max(m.height-pageStyle.GetVerticalFrameSize()-4, 1)
}

func (m Model) bodyLines() []string {
	p := m.current()

	switch {
	case p.loading:
		return []string{"Loading..."}
	case p.err != nil:
		return []string{"Couldn't load this page. Press r to try again."}
	case p.content.text != nil:
		return strings.Split(p.content.text(m.bodyWidth()), "\n")
	case len(p.content.items) == 0:
		return []string{"Nothing here yet."}
	}

	var lines []string
	for i, item := range p.content.items {
		if i == p.selected {
			lines = append(lines, selectedStyle.MaxWidth(m.bodyWidth()).Render("> "+item.label))
		} else {
			lines = append(lines, normalStyle.MaxWidth(m.bodyWidth()).Render("  "+item.label))
		}
	}
	return lines
}

func (m Model) View() tea.View {
	p := m.current()
	lines := m.bodyLines()
	height := m.bodyHeight()

	start := p.scroll
	if len(p.content.items) > 0 {
		start = max(p.selected-height+1, 0) // keep the selection visible
	}
	end := min(start+height, len(lines))

	// Fill the page so that the border and the help line stay in place.
	body := lipgloss.NewStyle().Height(height).Render(strings.Join(lines[start:end], "\n"))

	view := tea.NewView(pageStyle.Width(min(m.width, maxPageWidth)).Render(
		m.navigation() + "\n\n" +
			body + "\n\n" +
			lipgloss.NewStyle().MaxWidth(m.bodyWidth()).Render(m.help()),
	))
	view.AltScreen = true
	return view
}

// navigation renders the tabs on one line, or only the active one if they
// don't all fit.
func (m Model) navigation() string {
	var labels []string
	for i, t := range m.tabs {
		style := normalStyle
		if i == m.active {
			style = selectedStyle
		}
		labels = append(labels, style.Render(t.pages[0].title))
	}

	if nav := strings.Join(labels, "   "); lipgloss.Width(nav) <= m.bodyWidth() {
		return nav
	}
	return lipgloss.NewStyle().MaxWidth(m.bodyWidth()).Render("< " + labels[m.active] + " >")
}

func (m Model) help() string {
	keys := []string{"←/→ switch", "↑/↓ move"}
	if len(m.current().content.items) > 0 {
		keys = append(keys, "enter open")
	}
	if len(m.tabs[m.active].pages) > 1 {
		keys = append(keys, "esc back")
	}
	return strings.Join(append(keys, "q quit"), ", ")
}

func clamp(v, low, high int) int {
	return max(low, min(v, high))
}
