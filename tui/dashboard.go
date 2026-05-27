package tui

import (
	tea "charm.land/bubbletea/v2"
)

type dashboardModel struct{}

func newDashboard() dashboardModel                                   { return dashboardModel{} }
func (m dashboardModel) Init() tea.Cmd                               { return nil }
func (m dashboardModel) Update(msg tea.Msg) (dashboardModel, tea.Cmd) { return m, nil }
func (m dashboardModel) View() string                                { return "dashboard placeholder" }

func (m dashboardModel) Status() Status {
	return Status{Mode: "DASHBOARD", Left: "today · placeholder"}
}
