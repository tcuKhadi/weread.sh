// internal/tui/view.go
package tui

import "fmt"

func (m Model) View() string {
	switch m.state {
	case stateMenu:
		return m.viewMenu()
	default:
		return m.viewSection()
	}
}

func (m Model) viewMenu() string {
	s := titleStyle.Render("weread.sh") + "\n\n"
	for i, section := range m.sections {
		cursor := " "
		style := normalStyle
		if i == m.menuIndex {
			cursor = ">"
			style = selectedStyle
		}
		s += fmt.Sprintf("%s %s\n", cursor, style.Render(section))
	}
	s += "\n" + normalStyle.Render("up/down to navigate, enter to select, q to quit")
	return s
}

func (m Model) viewSection() string {
	name := m.sections[int(m.state)-1]
	items := storiesForSection(m.state)

	s := titleStyle.Render(name) + "\n\n"

	if len(items) == 0 {
		s += normalStyle.Render("no content loaded") + "\n\n"
	} else {
		for _, story := range items {
			s += selectedStyle.Render(story.Title) + "\n"
			s += normalStyle.Render(story.Summary) + "\n"
			s += normalStyle.Render(story.URL) + "\n\n"
		}
	}

	s += normalStyle.Render("esc to return, q to quit")
	return s
}