package tui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

var boxStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 2)

func (m Model) View() string {
	switch m.state {
	case stateMenu:
		return m.viewMenu()
	case stateStoryDetail:
		return m.viewStoryDetail()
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
	return boxStyle.Width(m.width - 4).Render(s)

}

func (m Model) viewSection() string {
	name := m.sections[int(m.state)-1]
	items := storiesForSection(m.state)

	body := titleStyle.Render(name) + "\n\n"

	if len(items) == 0 {
		body += normalStyle.Render("no content loaded") + "\n\n"
	} else {
		for i, story := range items {
			cursor := " "
			style := normalStyle
			if i == m.cursor {
				cursor = ">"
				style = selectedStyle
			}
			body += fmt.Sprintf("%s %s\n", cursor, style.Render(story.Title))
		}
		body += "\n"
	}

	body += normalStyle.Render("up/down navigate, enter to read, esc to return, q to quit")
	return boxStyle.Width(m.width - 4).Render(body)
}

func (m Model) viewStoryDetail() string {
	s := m.selectedStory
	body := titleStyle.Render(s.Title) + "\n\n"
	body += normalStyle.Render(s.Summary) + "\n\n"
	body += normalStyle.Render(s.URL) + "\n\n"
	body += normalStyle.Render("esc to return, q to quit")
	return boxStyle.Width(m.width - 4).Render(body)
}