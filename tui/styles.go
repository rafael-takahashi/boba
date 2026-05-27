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

	formTitleStyle        = lg.NewStyle().Foreground(lg.Color("#e2a955")).Bold(true)
	formSubtitleStyle     = lg.NewStyle().Foreground(lg.Color("#b9b1a0"))
	formBreadcrumbDim     = lg.NewStyle().Foreground(lg.Color("#837c6e"))
	formBreadcrumbActive  = lg.NewStyle().Foreground(lg.Color("#ecdfc8")).Bold(true)
	formBreadcrumbSep     = lg.NewStyle().Foreground(lg.Color("#d99a4e")).Bold(true)
	formLabelStyle        = lg.NewStyle().Foreground(lg.Color("#837c6e")).Width(12).Align(lg.Right).PaddingRight(2)
	formBorderFocused     = lg.NewStyle().Border(lg.NormalBorder()).BorderForeground(lg.Color("#d99a4e")).Padding(0, 1)
	formBorderBlurred     = lg.NewStyle().Border(lg.NormalBorder()).BorderForeground(lg.Color("#5b554b")).Padding(0, 1)
	formStaticHintStyle   = lg.NewStyle().Foreground(lg.Color("#837c6e")).Italic(true)
	formErrorStyle        = lg.NewStyle().Foreground(lg.Color("#d97560")).Bold(true)
	formHintLabelStyle    = lg.NewStyle().Foreground(lg.Color("#b9b1a0"))
	formHintKeyStyle      = lg.NewStyle().Foreground(lg.Color("#ecdfc8")).Bold(true)
	formHintActiveStyle   = lg.NewStyle().Foreground(lg.Color("#d99a4e")).Bold(true)
	formHintDisabledStyle = lg.NewStyle().Foreground(lg.Color("#5b554b"))
)
