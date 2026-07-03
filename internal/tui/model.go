// internal/tui/model.go
package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/ssh"
	gossh "golang.org/x/crypto/ssh"
)

type sessionState int

const (
	stateMenu sessionState = iota
	stateAITools
	stateCLITools
	stateOSSTrends
	stateLangDigest
)

type Model struct {
	state       sessionState
	width       int
	height      int
	fingerprint string
	menuIndex   int
	sections    []string
}

func Handler(s ssh.Session) (tea.Model, []tea.ProgramOption) {
	pk := s.PublicKey()
	fp := ""
	if pk != nil {
		fp = gossh.FingerprintSHA256(pk)
	}

	m := Model{
		state:       stateMenu,
		fingerprint: fp,
		sections: []string{
			"Vibe Coding Tooling",
			"CLI/Terminal Tooling",
			"Open Source / Repo Trends",
			"Language-Specific Digests",
		},
	}

	return m, []tea.ProgramOption{tea.WithAltScreen()}
}

func (m Model) Init() tea.Cmd {
	return nil
}

var titleStyle = lipgloss.NewStyle().Bold(true).Padding(0, 1)
var selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)
var normalStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))