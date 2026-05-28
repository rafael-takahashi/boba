package tui

import (
	"strings"
	"time"

	lg "charm.land/lipgloss/v2"
)

// Chrome is the per-view content of the top header bar. Both fields are
// already-styled strings — the root renders the surrounding box border.
type Chrome struct {
	Left  string
	Right string
}

// Chromer is implemented by views that customize the top chrome bar.
type Chromer interface {
	Chrome() Chrome
}

func defaultChrome() Chrome {
	return brandChrome(time.Now())
}

func brandChrome(date time.Time) Chrome {
	brand := chromeBrandStyle.Render("boba")
	right := chromeRightStyle.Render(date.Format("Mon 2 Jan 2006"))
	return Chrome{Left: brand, Right: right}
}

func renderChromeRow(innerW int, c Chrome) string {
	leftW := lg.Width(c.Left)
	rightW := lg.Width(c.Right)
	gap := max(innerW-leftW-rightW, 1)
	return c.Left + strings.Repeat(" ", gap) + c.Right
}
