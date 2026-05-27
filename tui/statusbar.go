package tui

import (
	"fmt"
	"strings"

	lg "charm.land/lipgloss/v2"
)

type Status struct {
	Mode  string
	Left  string
	Right string
}

func (a App) status() Status {
	if a.modal != nil {
		return a.modal.Status()
	}
	switch a.current {
	case ViewDashboard:
		return a.dashboard.Status()
	case ViewFoods:
		return a.foods.Status()
	}
	return Status{}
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
