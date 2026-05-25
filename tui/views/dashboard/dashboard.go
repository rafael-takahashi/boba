package dashboard

import (
	tea "charm.land/bubbletea/v2"
	"github.com/rafael-takahashi/boba/tui/status"
)

type Model struct{}

func New() Model                                    { return Model{} }
func (m Model) Init() tea.Cmd                       { return nil }
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) { return m, nil }
func (m Model) View() string                        { return "dashboard placeholder" }

func (m Model) Status() status.Status {
	return status.Status{Mode: "DASHBOARD", Left: "today · placeholder"}
}
