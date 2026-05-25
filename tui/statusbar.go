package tui

import (
	"fmt"
	"strings"

	lg "charm.land/lipgloss/v2"
	"github.com/rafael-takahashi/boba/tui/status"
)

var (
	modeChipStyle = lg.NewStyle().
			Bold(true).
			Padding(0, 1).
			Foreground(lg.Color("#000")).
			Background(lg.Color("#d99a4e"))

	statusBarBg = lg.NewStyle().
			Background(lg.Color("#14110b")).
			Foreground(lg.Color("#888"))
)

func (a App) status() status.Status {
	if a.modal != nil {
		return a.modal.Status()
	}
	switch a.current {
	case ViewDashboard:
		return a.dashboard.Status()
	case ViewFoods:
		return a.foods.Status()
	}
	return status.Status{}
}

func (a App) statusBar() string {
	s := a.status()
	left := modeChipStyle.Render(s.Mode) + " " + s.Left
	right := fmt.Sprintf("DB: %s · v%s", a.dbPath, a.version)

	leftW, rightW := lg.Width(left), lg.Width(right)
	gap := a.width - leftW - rightW
	if gap < 1 {
		gap = 1
	}
	return statusBarBg.Width(a.width).Render(left + strings.Repeat(" ", gap) + right)
}
