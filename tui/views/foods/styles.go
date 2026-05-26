package foods

import lg "charm.land/lipgloss/v2"

var (
	searchLabelStyle  = lg.NewStyle().Foreground(lg.Color("#b9b1a0"))
	searchPromptStyle = lg.NewStyle().Foreground(lg.Color("#d29a5f")).Bold(true)
	searchQueryStyle  = lg.NewStyle().Foreground(lg.Color("#ecdfc8")).Bold(true)
)
