// internal/tui/update.go
package tui

import tea "github.com/charmbracelet/bubbletea"

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
	switch m.state {
	case stateMenu:
		return m.updateMenu(msg)
	case stateStoryDetail:
		return m.updateStoryDetail(msg)
	default:
		return m.updateSection(msg)
	}
	}
	return m, nil
}

func (m Model) updateMenu(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "up", "k":
		if m.menuIndex > 0 {
			m.menuIndex--
		}
	case "down", "j":
		if m.menuIndex < len(m.sections)-1 {
			m.menuIndex++
		}
	case "enter":
		m.state = sessionState(m.menuIndex + 1)
	}
	return m, nil
}

func (m Model) updateSection(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	items := storiesForSection(m.state)

	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "esc":
		m.state = stateMenu
		m.cursor = 0
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(items)-1 {
			m.cursor++
		}
	case "enter":
		if len(items) > 0 {
			m.prevState = m.state
			m.selectedStory = &items[m.cursor]
			m.state = stateStoryDetail
		}
	}
	return m, nil
}

func (m Model) updateStoryDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "esc":
		m.state = m.prevState
		m.selectedStory = nil
	}
	return m, nil
}