package tui

import lg "charm.land/lipgloss/v2"

var (
	modeChipStyle = lg.NewStyle().
			Bold(true).
			Padding(0, 1).
			Foreground(lg.Color("#000")).
			Background(lg.Color("#d99a4e"))

	statusBarBg = lg.NewStyle().
			Background(lg.Color("#14110b")).
			Foreground(lg.Color("#888"))

	searchLabelStyle  = lg.NewStyle().Foreground(lg.Color("#b9b1a0"))
	searchPromptStyle = lg.NewStyle().Foreground(lg.Color("#d29a5f")).Bold(true)
	searchQueryStyle  = lg.NewStyle().Foreground(lg.Color("#ecdfc8")).Bold(true)
)
