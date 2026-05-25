package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/rafael-takahashi/boba/tui/status"
)

type Modal interface {
	Init() tea.Cmd
	Update(msg tea.Msg) (Modal, tea.Cmd)
	View() string
	Status() status.Status
}

type dismissModalMsg struct{}

func DismissModal() tea.Cmd {
	return func() tea.Msg { return dismissModalMsg{} }
}

// debugModal: throwaway, delete when Quick-Add (M3) lands.
type debugModal struct{}

func (m debugModal) Init() tea.Cmd { return nil }
func (m debugModal) Update(msg tea.Msg) (Modal, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok && k.String() == "esc" {
		return m, DismissModal()
	}
	return m, nil
}
func (m debugModal) View() string {
	return "┌──────────────┐\n│ debug modal  │\n│ esc to close │\n└──────────────┘"
}
func (m debugModal) Status() status.Status {
	return status.Status{Mode: "ENTRY", Left: "press esc to close"}
}
