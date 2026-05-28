package tui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
)

// addEntryModal is the "add entry" overlay (ctrl+a from the dashboard). Stub
// data for now: typing filters a static catalog, and tab reveals a grams input.
// No store or entry persistence yet.
type addEntryModal struct {
	catalog      []pickMatch
	matches      []pickMatch
	query        string
	cursor       int
	grams        string
	gramsFocused bool
}

// pickMatch is one row of the match list plus the per-100g facts shown on the
// "selected:" line. p/c/f are pre-formatted (they carry decimals).
type pickMatch struct {
	name string
	kcal int
	p    string
	c    string
	f    string
}

// Inner list-box geometry. innerW is the width between the box's vertical
// borders; the column widths below sum to it.
const (
	pickInnerW   = 54
	pickColCur   = 2
	pickColName  = 19
	pickColKcal  = 11
	pickColGap   = 2
	pickColMacro = 18
	pickColPad   = 2
	pickGramsMax = 6
)

func newAddEntryModal() addEntryModal {
	catalog := []pickMatch{
		{name: "Rice, white", kcal: 130, p: "2.7", c: "28", f: "0.3"},
		{name: "Rice, brown", kcal: 111, p: "2.6", c: "23", f: "0.9"},
		{name: "Rice cakes", kcal: 35, p: "0.8", c: "7", f: "0.3"},
		{name: "Oats, rolled", kcal: 379, p: "13.2", c: "67", f: "6.5"},
		{name: "Chicken breast", kcal: 120, p: "22.5", c: "0", f: "2.6"},
		{name: "Greek yogurt", kcal: 73, p: "10", c: "4", f: "2"},
		{name: "Banana", kcal: 89, p: "1.1", c: "23", f: "0.3"},
		{name: "Almonds", kcal: 579, p: "21", c: "22", f: "49"},
	}
	return addEntryModal{
		catalog: catalog,
		matches: catalog,
	}
}

func (m addEntryModal) Init() tea.Cmd { return nil }

func (m addEntryModal) Update(msg tea.Msg) (Modal, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	if m.gramsFocused {
		return m.updateGrams(k)
	}
	return m.updateSearch(k)
}

// updateSearch handles keys while the search/list step has focus.
func (m addEntryModal) updateSearch(k tea.KeyMsg) (Modal, tea.Cmd) {
	switch k.String() {
	case "esc":
		return m, DismissModal()
	case "tab", "enter":
		if len(m.matches) > 0 {
			m.gramsFocused = true
		}
	case "up":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down":
		if m.cursor < len(m.matches)-1 {
			m.cursor++
		}
	case "backspace":
		if len(m.query) > 0 {
			m.query = m.query[:len(m.query)-1]
			m.refresh()
		}
	case "space":
		if len(m.query) < maxSearchLength {
			m.query += " "
			m.refresh()
		}
	default:
		s := k.String()
		if len(m.query) < maxSearchLength && utf8.RuneCountInString(s) == 1 {
			m.query += s
			m.refresh()
		}
	}
	return m, nil
}

// updateGrams handles keys while the grams input has focus.
func (m addEntryModal) updateGrams(k tea.KeyMsg) (Modal, tea.Cmd) {
	switch k.String() {
	case "esc":
		return m, DismissModal()
	case "enter":
		// Persistence is wired later; for now a completed add just closes.
		return m, DismissModal()
	case "tab", "shift+tab":
		m.gramsFocused = false
	case "backspace":
		if len(m.grams) > 0 {
			m.grams = m.grams[:len(m.grams)-1]
		}
	default:
		s := k.String()
		if utf8.RuneCountInString(s) != 1 || len(m.grams) >= pickGramsMax {
			return m, nil
		}
		// Tentatively append and keep only if it stays a valid non-negative
		// number with at most one decimal — same rule as the food form macros.
		if candidate := m.grams + s; validateNumeric(candidate) == nil {
			m.grams = candidate
		}
	}
	return m, nil
}

// refresh filters the catalog by the query (case-insensitive substring on name)
// and resets the cursor, mirroring foodModel.refresh.
func (m *addEntryModal) refresh() {
	q := strings.ToLower(m.query)
	if q == "" {
		m.matches = m.catalog
	} else {
		var filtered []pickMatch
		for _, mt := range m.catalog {
			if strings.Contains(strings.ToLower(mt.name), q) {
				filtered = append(filtered, mt)
			}
		}
		m.matches = filtered
	}
	m.cursor = 0
}

func (m addEntryModal) View() string {
	lines := []string{addTitle.Render("add entry"), "", m.searchRow(), ""}
	lines = append(lines, m.listBox()...)
	if len(m.matches) > 0 {
		lines = append(lines, "", m.selectedLine(m.matches[m.cursor]))
	}
	if m.gramsFocused {
		lines = append(lines, "", m.gramsRow())
	}
	lines = append(lines, "", m.hints())

	// Pad every line to a width that holds the widest possible content, so the
	// panel stays a fixed width regardless of which foods the filter shows or
	// which one is selected. The "selected:" line is the widest line and varies
	// per food, so size against the whole (immutable) catalog, not the current
	// matches.
	maxW := 0
	for _, l := range lines {
		if w := lg.Width(l); w > maxW {
			maxW = w
		}
	}
	for _, mt := range m.catalog {
		if w := lg.Width(m.selectedLine(mt)); w > maxW {
			maxW = w
		}
	}
	for i, l := range lines {
		lines[i] = addPanelFill.Width(maxW).Render(l)
	}
	return modalPanelStyle.Render(lg.JoinVertical(lg.Left, lines...))
}

// searchRow renders the foods-style "Search:  / query   · N matches" line. A
// block caret trails the query while the search step has focus.
func (m addEntryModal) searchRow() string {
	count := fmt.Sprintf("· %d matches", len(m.catalog))
	if m.query != "" {
		count = fmt.Sprintf("filtered · %d / %d", len(m.matches), len(m.catalog))
	}
	query := addSearchQuery.Render(m.query)
	if !m.gramsFocused {
		query += addCaret.Render(" ")
	}
	return lg.JoinHorizontal(lg.Top,
		addSearchLabel.Render("Search:"), addPanelFill.Render("  "),
		addSearchPrompt.Render("/"), addPanelFill.Render(" "),
		query, addPanelFill.Render("   "),
		addSearchCount.Render(count),
	)
}

// gramsRow renders the "Enter grams › 200" input shown once the grams step has
// focus; the block caret always trails it here.
func (m addEntryModal) gramsRow() string {
	return lg.JoinHorizontal(lg.Top,
		addGramsLabel.Render("Enter grams "),
		addSearchPrompt.Render("› "),
		addGramsValue.Render(m.grams),
		addCaret.Render(" "),
	)
}

// listBox renders the titled match box: a "╭─ N matches ──╮" top edge, one row
// per match, blank rows padding to a constant height, and the bottom edge.
func (m addEntryModal) listBox() []string {
	title := fmt.Sprintf("%d matches", len(m.matches))
	const boxW = pickInnerW + 2
	dashes := max(boxW-3-lg.Width(title)-2, 0)
	top := addModalBox.Render("╭─ ") + addModalTitle.Render(title) +
		addModalBox.Render(" "+strings.Repeat("─", dashes)+"╮")

	blank := lg.JoinHorizontal(lg.Top,
		addModalBox.Render("│"), addPanelFill.Width(pickInnerW).Render(""), addModalBox.Render("│"))

	rows := make([]string, 0, len(m.catalog)+2)
	rows = append(rows, top)
	for i, mt := range m.matches {
		rows = append(rows, m.row(mt, i == m.cursor))
	}
	// Pad to a constant row count so the box height stays fixed as the filter
	// narrows the match list.
	for pad := len(m.catalog) - len(m.matches); pad > 0; pad-- {
		rows = append(rows, blank)
	}
	rows = append(rows, addModalBox.Render("╰"+strings.Repeat("─", pickInnerW)+"╯"))
	return rows
}

func (m addEntryModal) row(mt pickMatch, selected bool) string {
	kcal := fmt.Sprintf("%d kcal", mt.kcal)
	macros := fmt.Sprintf("%sp / %sc / %sf", mt.p, mt.c, mt.f)
	if selected {
		body := lg.JoinHorizontal(lg.Top,
			addSelCursor.Width(pickColCur).Render("▸ "),
			addSelName.Width(pickColName).Render(mt.name),
			addSelKcal.Width(pickColKcal).Align(lg.Right).Render(kcal),
			addSelDesc.Width(pickColGap).Render(""),
			addSelDesc.Width(pickColMacro).Align(lg.Right).Render(macros),
			addSelDesc.Width(pickColPad).Render(""),
		)
		return lg.JoinHorizontal(lg.Top, addBarSel.Render("│"), body, addModalBox.Render("│"))
	}
	body := lg.JoinHorizontal(lg.Top,
		addPanelFill.Width(pickColCur).Render(""),
		addRowName.Width(pickColName).Render(mt.name),
		addRowKcal.Width(pickColKcal).Align(lg.Right).Render(kcal),
		addPanelFill.Width(pickColGap).Render(""),
		addRowDesc.Width(pickColMacro).Align(lg.Right).Render(macros),
		addPanelFill.Width(pickColPad).Render(""),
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
	if m.gramsFocused {
		return lg.JoinHorizontal(lg.Top,
			pill("⏎", "add", true), gap,
			pill("shift+tab", "back", false), gap,
			pill("esc", "cancel", false),
		)
	}
	return lg.JoinHorizontal(lg.Top,
		pill("↑↓", "select", false), gap,
		pill("tab", "grams", true), gap,
		pill("esc", "cancel", false),
	)
}

func (m addEntryModal) Keybindings() []KeyHint {
	if m.gramsFocused {
		return []KeyHint{
			{Key: "⏎", Label: "add", Primary: true},
			{Key: "shift+tab", Label: "back"},
			{Key: "esc", Label: "cancel"},
		}
	}
	return []KeyHint{
		{Key: "↑↓", Label: "select"},
		{Key: "tab", Label: "grams", Primary: true},
		{Key: "esc", Label: "cancel"},
	}
}
