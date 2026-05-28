package tui

import (
	tea "charm.land/bubbletea/v2"
)

type Modal interface {
	Init() tea.Cmd
	Update(msg tea.Msg) (Modal, tea.Cmd)
	View() string
}

type dismissModalMsg struct{}

func DismissModal() tea.Cmd {
	return func() tea.Msg { return dismissModalMsg{} }
}
