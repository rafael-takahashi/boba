package tui

import (
	"fmt"
	"image/color"
	"strings"

	lg "charm.land/lipgloss/v2"
	"github.com/rafael-takahashi/boba/units"
)

// macroRowInput is one row of the dashboard's macro section.
type macroRowInput struct {
	label   string
	current units.Tenths
	target  units.Tenths
	unit    units.Unit
	color   color.Color
}

// renderMacroBars renders the four rows as a single block with column-aligned
// bars, value text and percentage. Values are right-aligned within a uniform
// values column; bars all end at the same x position.
func renderMacroBars(rows []macroRowInput) string {
	const labelW = 10
	const barW = 64

	// Pre-compute right-aligned value strings so we can find the column width.
	values := make([]string, len(rows))
	maxV := 0
	for i, r := range rows {
		values[i] = fmt.Sprintf("%s / %s %s", r.current.ToString(), r.target.ToString(), r.unit)
		if w := lg.Width(values[i]); w > maxV {
			maxV = w
		}
	}

	out := make([]string, len(rows))
	for i, r := range rows {
		pct := 0
		if r.target > 0 {
			pct = int(r.current) * 100 / int(r.target)
		}
		capped := min(pct, 100)
		filledN := barW * capped / 100
		emptyN := barW - filledN

		filled := lg.NewStyle().Foreground(r.color).Background(colorBarBg).Render(strings.Repeat("█", filledN))
		empty := macroBarEmpty.Render(strings.Repeat("░", emptyN))

		label := macroLabelStyle.Render(r.label)
		// Right-align the value string to maxV cells.
		valPadded := strings.Repeat(" ", maxV-lg.Width(values[i])) + values[i]
		val := macroValueStyle.Render(valPadded)
		perc := macroPercentStyle.Render(fmt.Sprintf("%3d%%", pct))

		out[i] = lg.JoinHorizontal(lg.Top, label, filled, empty, "  ", val, "  ", perc)
	}
	return lg.JoinVertical(lg.Left, out...)
}
