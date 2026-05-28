package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
)

// addEntryModal is the food-pick step of "add entry" (ctrl+a from the
// dashboard). Interface-only for now: static stub matches, no store or entry
// wiring. The grams step and edit variant are not built yet.
type addEntryModal struct {
	query   string
	matches []pickMatch
	cursor  int
}

// pickMatch is one row of the match list plus the per-100g facts shown on the
// "selected:" line. p/c/f are pre-formatted (they carry decimals).
type pickMatch struct {
	name string
	desc string
	kcal int
	p    string
	c    string
	f    string
}

// Inner list-box geometry. innerW is the width between the box's vertical
// borders; the column widths below sum to it.
const (
	pickInnerW   = 50
	pickColCur   = 2
	pickColName  = 14
	pickColDesc  = 22
	pickColKcal  = 12
)

func newAddEntryModal() addEntryModal {
	return addEntryModal{
		query: "rice",
		matches: []pickMatch{
			{name: "Rice, white", desc: "long-grain · cooked", kcal: 130, p: "2.7", c: "28", f: "0.3"},
			{name: "Rice, brown", desc: "long-grain · cooked", kcal: 111, p: "2.6", c: "23", f: "0.9"},
			{name: "Rice cakes", desc: "plain", kcal: 35, p: "0.8", c: "7", f: "0.3"},
		},
	}
}

func (m addEntryModal) Init() tea.Cmd { return nil }

func (m addEntryModal) Update(msg tea.Msg) (Modal, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch k.String() {
	case "esc":
		return m, DismissModal()
	case "up":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down":
		if m.cursor < len(m.matches)-1 {
			m.cursor++
		}
	}
	return m, nil
}

func (m addEntryModal) View() string {
	lines := []string{m.breadcrumb(), ""}
	lines = append(lines, m.listBox()...)
	lines = append(lines, "", m.selectedLine(m.matches[m.cursor]), "", m.hints())

	// Pad every line to a width that holds the widest possible content, so the
	// panel does not resize as the cursor changes which food is selected: the
	// "selected:" line is the widest line and varies per match.
	maxW := 0
	for _, l := range lines {
		if w := lg.Width(l); w > maxW {
			maxW = w
		}
	}
	for _, mt := range m.matches {
		if w := lg.Width(m.selectedLine(mt)); w > maxW {
			maxW = w
		}
	}
	for i, l := range lines {
		lines[i] = addPanelFill.Width(maxW).Render(l)
	}
	return modalPanelStyle.Render(lg.JoinVertical(lg.Left, lines...))
}

func (m addEntryModal) breadcrumb() string {
	sep := addCrumbSep.Render(" › ")
	return lg.JoinHorizontal(lg.Top,
		addCrumbDim.Render("add entry"), sep,
		addCrumbDim.Render("food"), sep,
		addCrumbActive.Render(m.query),
	)
}

// listBox renders the titled match box: a "╭─ N matches ──╮" top edge, one row
// per match, a blank spacer row, and the bottom edge.
func (m addEntryModal) listBox() []string {
	title := fmt.Sprintf("%d matches", len(m.matches))
	const boxW = pickInnerW + 2
	dashes := max(boxW-3-lg.Width(title)-2, 0)
	top := addModalBox.Render("╭─ ") + addModalTitle.Render(title) +
		addModalBox.Render(" "+strings.Repeat("─", dashes)+"╮")

	rows := make([]string, 0, len(m.matches)+3)
	rows = append(rows, top)
	for i, mt := range m.matches {
		rows = append(rows, m.row(mt, i == m.cursor))
	}
	blank := lg.JoinHorizontal(lg.Top,
		addModalBox.Render("│"), addPanelFill.Width(pickInnerW).Render(""), addModalBox.Render("│"))
	bottom := addModalBox.Render("╰" + strings.Repeat("─", pickInnerW) + "╯")
	rows = append(rows, blank, bottom)
	return rows
}

func (m addEntryModal) row(mt pickMatch, selected bool) string {
	kcal := fmt.Sprintf("%d kcal", mt.kcal)
	if selected {
		body := lg.JoinHorizontal(lg.Top,
			addSelCursor.Width(pickColCur).Render("▸ "),
			addSelName.Width(pickColName).Render(mt.name),
			addSelDesc.Width(pickColDesc).Render(mt.desc),
			addSelKcal.Width(pickColKcal).Align(lg.Right).Render(kcal),
		)
		return lg.JoinHorizontal(lg.Top, addBarSel.Render("│"), body, addModalBox.Render("│"))
	}
	body := lg.JoinHorizontal(lg.Top,
		addPanelFill.Width(pickColCur).Render(""),
		addRowName.Width(pickColName).Render(mt.name),
		addRowDesc.Width(pickColDesc).Render(mt.desc),
		addRowKcal.Width(pickColKcal).Align(lg.Right).Render(kcal),
	)
	return lg.JoinHorizontal(lg.Top, addModalBox.Render("│"), body, addModalBox.Render("│"))
}

func (m addEntryModal) selectedLine(mt pickMatch) string {
	dot := addDot.Render("  ·  ")
	return lg.JoinHorizontal(lg.Top,
		addSelLabel.Render("selected:  "),
		addSelValName.Render(mt.name), dot,
		addSelKcalVal.Render(fmt.Sprintf("%d kcal/100g", mt.kcal)), dot,
		addMacroVal.Render(fmt.Sprintf("%sp / %sc / %sf", mt.p, mt.c, mt.f)),
	)
}

func (m addEntryModal) hints() string {
	gap := addPanelFill.Render("   ")
	pill := func(key, label string, primary bool) string {
		chip := addKeyNeutral
		if primary {
			chip = addKeyPrimary
		}
		return chip.Render(" "+key+" ") + addHintLabel.Render(" "+label)
	}
	return lg.JoinHorizontal(lg.Top,
		pill("↑↓", "select", false), gap,
		pill("⏎", "pick", true), gap,
		pill("tab", "grams", false), gap,
		pill("esc", "cancel", false),
	)
}

func (m addEntryModal) Keybindings() []KeyHint {
	return []KeyHint{
		{Key: "↑↓", Label: "select"},
		{Key: "⏎", Label: "pick", Primary: true},
		{Key: "tab", Label: "grams"},
		{Key: "esc", Label: "cancel"},
	}
}
