package tui

import lg "charm.land/lipgloss/v2"

// Palette tokens — sourced from design/Boba TUI.html `:root`.
var (
	colorAmber   = lg.Color("#e2a955")
	colorAmber2  = lg.Color("#e4b37f")
	colorAmber3  = lg.Color("#b07f48")
	colorSage    = lg.Color("#9bb88b")
	colorCream   = lg.Color("#ecdfc8")
	colorFg      = lg.Color("#f1ece1") // near-white warm, design --fg
	colorFgDim   = lg.Color("#b9b1a0")
	colorFgMute  = lg.Color("#837c6e")
	colorFgFaint = lg.Color("#5b554b")
	colorBorder  = lg.Color("#5b554b")
	colorRed     = lg.Color("#d97560")
	colorBarBg   = lg.Color("#3a3327")
	colorTermBg  = lg.Color("#19150f") // single flat background paint
	colorSelBg   = lg.Color("#2b2217")
	colorPanelBg = lg.Color("#1f1a13") // modal/overlay surface
)

// Macro color identity — the single source of truth for representing each
// macro/metric with color anywhere in the UI. Use these (never the raw palette
// tokens) whenever a color stands in for calories or a macro.
var (
	colorCalories = colorAmber3
	colorProtein  = colorAmber2
	colorCarbs    = colorSage
	colorFat      = colorAmber
)

var (
	// Chrome (top bar above the body)
	chromeBorderStyle   = lg.NewStyle().Foreground(colorBorder)
	chromeBrandStyle    = lg.NewStyle().Foreground(colorAmber).Bold(true)
	chromeTitleStyle    = lg.NewStyle().Foreground(colorCream).Bold(true)
	chromeSubtitleStyle = lg.NewStyle().Foreground(colorFgDim)
	chromeRightStyle    = lg.NewStyle().Foreground(colorFgDim)
	chromeOnlineDot     = lg.NewStyle().Foreground(colorSage)

	// Body container (main content area, sides + bottom drawn by lipgloss).
	bodyBorderStyle = lg.NewStyle().
			Border(lg.NormalBorder()).
			BorderForeground(colorBorder).
			Padding(0, 2)

	// Search row (Foods, Quick-Add)
	searchLabelStyle  = lg.NewStyle().Foreground(colorFgDim)
	searchPromptStyle = lg.NewStyle().Foreground(colorAmber).Bold(true)
	searchQueryStyle  = lg.NewStyle().Foreground(colorCream).Bold(true)
	searchCountStyle  = lg.NewStyle().Foreground(colorFgMute)

	// Form styles (kept stable for food_form.go).
	formBreadcrumbDim    = lg.NewStyle().Foreground(colorFgMute)
	formBreadcrumbActive = lg.NewStyle().Foreground(colorCream).Bold(true)
	formBreadcrumbSep    = lg.NewStyle().Foreground(colorAmber).Bold(true)
	formLabelStyle       = lg.NewStyle().Foreground(colorFgMute).Width(12).Align(lg.Right).PaddingRight(2)
	formBorderFocused    = lg.NewStyle().Border(lg.NormalBorder()).BorderForeground(colorAmber).Padding(0, 1)
	formBorderBlurred    = lg.NewStyle().Border(lg.NormalBorder()).BorderForeground(colorFgFaint).Padding(0, 1)
	formStaticHintStyle  = lg.NewStyle().Foreground(colorFgMute).Italic(true)
	formErrorStyle       = lg.NewStyle().Foreground(colorRed).Bold(true)
	formHintLabelStyle   = lg.NewStyle().Foreground(colorFgDim)

	// Footer hint pills (the row of `[chip] label …`).
	hintPrimaryKey = lg.NewStyle().Foreground(lg.Color("#1a1208")).Background(colorAmber).Bold(true).Padding(0, 1)
	hintNeutralKey = lg.NewStyle().Foreground(colorCream).Background(colorFgFaint).Bold(true).Padding(0, 1)
	hintLabelDim   = lg.NewStyle().Foreground(colorFgDim).Background(colorTermBg)

	// Dashboard
	dashSectionTitle = lg.NewStyle().Foreground(colorFgDim).Bold(true)
	dashSummaryValue = lg.NewStyle().Foreground(colorCream).Bold(true)
	dashSummaryLabel = lg.NewStyle().Foreground(colorFgDim)
	dashRowMuted     = lg.NewStyle().Foreground(colorFgMute)

	// Entries table (hand-rendered for cursor + selected row + total row).
	entryHeaderStyle  = lg.NewStyle().Foreground(colorFgDim)
	entryRowStyle     = lg.NewStyle().Foreground(colorFgDim)
	entryRowMuteStyle = lg.NewStyle().Foreground(colorFgMute)
	entrySelNameStyle = lg.NewStyle().Foreground(colorCream).Bold(true).Background(colorSelBg)
	entrySelCellStyle = lg.NewStyle().Foreground(colorCream).Background(colorSelBg)
	entrySelCursor    = lg.NewStyle().Foreground(colorAmber).Bold(true).Background(colorSelBg)
	entrySelKcalStyle = lg.NewStyle().Foreground(colorAmber).Background(colorSelBg)
	entryRowFgStyle   = lg.NewStyle().Foreground(colorFg)
	entryTotalLabel   = lg.NewStyle().Foreground(colorAmber).Bold(true)
	entryTotalValue   = lg.NewStyle().Foreground(colorAmber).Bold(true)
	entrySepStyle     = lg.NewStyle().Foreground(colorFgFaint)

	// Food preview panel (bottom of the foods view).
	previewRuleLabel  = lg.NewStyle().Foreground(colorFgDim)
	previewNameStyle  = lg.NewStyle().Foreground(colorCream).Bold(true)
	previewMetaStyle  = lg.NewStyle().Foreground(colorFgDim)
	previewValueStyle = lg.NewStyle().Foreground(colorCream)
	previewBarEmpty   = lg.NewStyle().Foreground(colorBarBg)

	// Macro bar (color is applied per-call, these are the structural styles).
	macroLabelStyle   = lg.NewStyle().Foreground(colorFgDim).Width(10)
	macroValueStyle   = lg.NewStyle().Foreground(colorCream)
	macroPercentStyle = lg.NewStyle().Foreground(colorAmber).Bold(true)
	macroBarEmpty     = lg.NewStyle().Foreground(colorBarBg)

	// Modal panels (centered overlays).
	modalPanelStyle = lg.NewStyle().
			Border(lg.RoundedBorder()).
			BorderForeground(colorBorder).
			Background(colorPanelBg).
			Padding(1, 3)
	modalDangerStyle = lg.NewStyle().
				Border(lg.RoundedBorder()).
				BorderForeground(colorRed).
				Background(colorPanelBg).
				Padding(1, 3)
	panelFillStyle  = lg.NewStyle().Background(colorPanelBg)
	confirmWarnIcon = lg.NewStyle().Foreground(colorRed).Bold(true).Background(colorPanelBg)
	confirmPrompt   = lg.NewStyle().Foreground(colorCream).Bold(true).Background(colorPanelBg)
	confirmItem     = lg.NewStyle().Foreground(colorCream).Bold(true).Background(colorPanelBg)
	confirmQ        = lg.NewStyle().Foreground(colorFgMute).Background(colorPanelBg)
	confirmYKey     = lg.NewStyle().Foreground(colorCream).Bold(true).Background(colorRed).Padding(0, 1)
	confirmNKey     = lg.NewStyle().Foreground(colorCream).Bold(true).Background(colorFgFaint).Padding(0, 1)

	// OFF Import (Screen 07)
	offHeaderText   = lg.NewStyle().Foreground(colorCream).Bold(true)
	offSubText      = lg.NewStyle().Foreground(colorFgDim)
	offFieldFocused = lg.NewStyle().Border(lg.NormalBorder()).BorderForeground(colorAmber).Padding(0, 1)
	offFieldBlurred = lg.NewStyle().Border(lg.NormalBorder()).BorderForeground(colorFgFaint).Padding(0, 1)
	offTableHeader  = lg.NewStyle().Foreground(colorFgDim).Bold(true)
	offRowSel       = lg.NewStyle().Foreground(colorCream).Bold(true)
	offRow          = lg.NewStyle().Foreground(colorFgDim)
	offRowMuted     = lg.NewStyle().Foreground(colorFgMute)
	offCodeStyle    = lg.NewStyle().Foreground(colorFgMute)
	offNutriA       = lg.NewStyle().Foreground(colorSage).Bold(true)
	offNutriB       = offNutriA
	offNutriC       = lg.NewStyle().Foreground(colorAmber2).Bold(true)
	offNutriD       = lg.NewStyle().Foreground(colorRed).Bold(true)
	offNutriE       = offNutriD

	// Help overlay
	helpKeyStyle   = lg.NewStyle().Foreground(colorCream).Bold(true)
	helpLabelStyle = lg.NewStyle().Foreground(colorFgDim)
	helpTitleStyle = lg.NewStyle().Foreground(colorAmber).Bold(true)

	// Add-entry modal (food pick step). Every segment carries the panel/selection
	// background so it composes correctly inside the centered overlay.
	addModalBox   = lg.NewStyle().Foreground(colorFgFaint).Background(colorPanelBg) // border glyphs
	addModalTitle = lg.NewStyle().Foreground(colorFgDim).Background(colorPanelBg)   // "N matches"
	addBarSel     = lg.NewStyle().Foreground(colorAmber).Bold(true).Background(colorPanelBg)
	addPanelFill  = lg.NewStyle().Background(colorPanelBg)

	addRowName = lg.NewStyle().Foreground(colorFg).Background(colorPanelBg)
	addRowDesc = lg.NewStyle().Foreground(colorFgMute).Background(colorPanelBg)
	addRowKcal = lg.NewStyle().Foreground(colorFgMute).Background(colorPanelBg)

	addSelCursor = lg.NewStyle().Foreground(colorAmber).Bold(true).Background(colorSelBg)
	addSelName   = lg.NewStyle().Foreground(colorCream).Bold(true).Background(colorSelBg)
	addSelDesc   = lg.NewStyle().Foreground(colorFgDim).Background(colorSelBg)
	addSelKcal   = lg.NewStyle().Foreground(colorAmber).Bold(true).Background(colorSelBg)

	// Title + search row + grams input (panel-bg variants of the foods search).
	addTitle        = lg.NewStyle().Foreground(colorCream).Bold(true).Background(colorPanelBg)
	addSearchLabel  = lg.NewStyle().Foreground(colorFgDim).Background(colorPanelBg)
	addSearchPrompt = lg.NewStyle().Foreground(colorAmber).Bold(true).Background(colorPanelBg)
	addSearchQuery  = lg.NewStyle().Foreground(colorCream).Bold(true).Background(colorPanelBg)
	addSearchCount  = lg.NewStyle().Foreground(colorFgMute).Background(colorPanelBg)
	addGramsLabel   = lg.NewStyle().Foreground(colorFgDim).Background(colorPanelBg)
	addGramsValue   = lg.NewStyle().Foreground(colorCream).Bold(true).Background(colorPanelBg)
	addCaret        = lg.NewStyle().Foreground(colorPanelBg).Background(colorCream)

	addSelLabel   = lg.NewStyle().Foreground(colorFgMute).Background(colorPanelBg)
	addSelValName = lg.NewStyle().Foreground(colorCream).Bold(true).Background(colorPanelBg)
	addDot        = lg.NewStyle().Foreground(colorFgMute).Background(colorPanelBg)
	addSelKcalVal = lg.NewStyle().Foreground(colorAmber).Bold(true).Background(colorPanelBg)
	addMacroVal   = lg.NewStyle().Foreground(colorFgDim).Background(colorPanelBg)

	addKeyNeutral = lg.NewStyle().Foreground(colorCream).Background(colorFgFaint).Bold(true)
	addKeyPrimary = lg.NewStyle().Foreground(lg.Color("#1a1208")).Background(colorAmber).Bold(true)
	addHintLabel  = lg.NewStyle().Foreground(colorFgDim).Background(colorPanelBg)
)
