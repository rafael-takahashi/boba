package tui

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/rafael-takahashi/boba/domain"
	"github.com/rafael-takahashi/boba/units"
)

type entryCreator interface {
	ListFoods(ctx context.Context) ([]domain.Food, error)
	InsertEntry(ctx context.Context, foodID int64, grams units.Tenths) error
}

// entrySavedMsg is the result of an InsertEntry. App dismisses the modal and
// reloads the dashboard on success, or routes it back here to show the error.
type entrySavedMsg struct {
	err error
}

type addEntryModal struct {
	store        entryCreator
	catalog      []domain.Food
	matches      []domain.Food
	query        string
	cursor       int
	windowStart  int
	grams        string
	gramsFocused bool
	loadErr      error
	saveErr      error
}

// List-box geometry. Set the column widths; pickInnerW (the body width between
// the box's │ borders) is their sum.
const (
	pickColCur   = 4
	pickColName  = 40
	pickColKcal  = 22
	pickColGap   = 4
	pickColMacro = 30
	pickColPad   = 4
	pickInnerW   = pickColCur + pickColName + pickColKcal +
		pickColGap + pickColMacro + pickColPad

	pickGramsMax = 6
	pickMaxRows  = 8
)

func newAddEntryModal(store entryCreator) addEntryModal {
	return addEntryModal{store: store}
}

func (m addEntryModal) loadFoods() tea.Cmd {
	return func() tea.Msg {
		rows, err := m.store.ListFoods(context.Background())
		if err != nil {
			err = fmt.Errorf("loading foods: %w", err)
		}
		return foodsLoadedMsg{foods: rows, err: err}
	}
}

func (m addEntryModal) insertCmd(foodID int64, grams units.Tenths) tea.Cmd {
	store := m.store
	return func() tea.Msg {
		return entrySavedMsg{err: store.InsertEntry(context.Background(), foodID, grams)}
	}
}

func (m addEntryModal) Init() tea.Cmd {
	return m.loadFoods()
}

func (m addEntryModal) Update(msg tea.Msg) (Modal, tea.Cmd) {
	switch msg := msg.(type) {
	case foodsLoadedMsg:
		m.catalog = msg.foods
		m.loadErr = msg.err
		m.refresh()
		return m, nil
	case entrySavedMsg:
		m.saveErr = msg.err
		return m, nil
	case tea.KeyPressMsg:
		if m.gramsFocused {
			return m.updateGrams(msg)
		}
		return m.updateSearch(msg)
	}
	return m, nil
}

func (m addEntryModal) View() string {
	lines := []string{addTitle.Render("Add entry"), "", m.searchRow(), ""}
	lines = append(lines, m.listBox()...)
	if len(m.matches) > 0 {
		lines = append(lines, "", m.selectedLine(m.matches[m.cursor]))
	}
	if m.gramsFocused {
		lines = append(lines, "", m.gramsRow())
	}
	if m.saveErr != nil {
		lines = append(lines, "", addErrStyle.Render("add failed: "+m.saveErr.Error()))
	} else if m.loadErr != nil {
		lines = append(lines, "", addErrStyle.Render(m.loadErr.Error()))
	}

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

func (m addEntryModal) Keybindings() []KeyHint {
	if m.gramsFocused {
		return []KeyHint{
			{Key: "⏎", Label: "add"},
			{Key: "shift+tab", Label: "back"},
			{Key: "esc", Label: "cancel"},
		}
	}
	return []KeyHint{
		{Key: "↑/↓", Label: "select"},
		{Key: "tab", Label: "grams"},
		{Key: "esc", Label: "cancel"},
	}
}

// --- helpers ---

func (m addEntryModal) updateSearch(k tea.KeyPressMsg) (Modal, tea.Cmd) {
	switch k.String() {
	case "esc":
		return m, DismissModal()
	case "tab", "enter":
		if len(m.matches) > 0 {
			m.gramsFocused = true
		}
	case "up":
		if len(m.matches) == 0 {
			return m, nil
		}
		if m.cursor > 0 {
			m.cursor--
		} else {
			m.cursor = len(m.matches) - 1
		}
		m.windowStart = windowStart(m.cursor, m.windowStart, pickMaxRows)
	case "down":
		if len(m.matches) == 0 {
			return m, nil
		}
		if m.cursor < len(m.matches)-1 {
			m.cursor++
		} else {
			m.cursor = 0
		}
		m.windowStart = windowStart(m.cursor, m.windowStart, pickMaxRows)
	case "backspace":
		if len(m.query) > 0 {
			_, size := utf8.DecodeLastRuneInString(m.query)
			m.query = m.query[:len(m.query)-size]
			m.refresh()
		}
	default:
		// k.Text holds the literal characters typed (empty for non-text keys,
		// " " for space); k.String() is a keybinding label and mangles non-ASCII.
		if k.Text != "" && utf8.RuneCountInString(m.query) < maxSearchLength {
			m.query += k.Text
			m.refresh()
		}
	}
	return m, nil
}

func (m addEntryModal) updateGrams(k tea.KeyPressMsg) (Modal, tea.Cmd) {
	switch k.String() {
	case "esc":
		return m, DismissModal()
	case "enter":
		if len(m.matches) == 0 || m.cursor < 0 || m.cursor >= len(m.matches) {
			return m, nil
		}
		// Refuse empty or zero grams — nothing to record, and a zero entry is
		// meaningless. Same rule as the edit-grams modal.
		g, err := units.ParseTenths(m.grams)
		if err != nil || g <= 0 {
			return m, nil
		}
		return m, m.insertCmd(m.matches[m.cursor].ID, g)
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

func (m *addEntryModal) refresh() {
	q := strings.ToLower(m.query)
	if q == "" {
		m.matches = m.catalog
	} else {
		var filtered []domain.Food
		for _, mt := range m.catalog {
			if strings.Contains(strings.ToLower(mt.Name), q) {
				filtered = append(filtered, mt)
			}
		}
		m.matches = filtered
	}
	m.cursor = 0
	m.windowStart = 0
}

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

func (m addEntryModal) gramsRow() string {
	return lg.JoinHorizontal(lg.Top,
		addGramsLabel.Render("Enter grams "),
		addSearchPrompt.Render("› "),
		addGramsValue.Render(m.grams),
		addCaret.Render(" "),
	)
}

func (m addEntryModal) listBox() []string {
	title := fmt.Sprintf("%d matches", len(m.matches))
	const boxW = pickInnerW + 2
	dashes := max(boxW-3-lg.Width(title)-2, 0)
	top := addModalBox.Render("╭─ ") + addModalTitle.Render(title) +
		addModalBox.Render(" "+strings.Repeat("─", dashes)+"╮")

	blank := lg.JoinHorizontal(lg.Top,
		addModalBox.Render("│"),
		addPanelFill.Width(pickInnerW).Render(""),
		addModalBox.Render("│"))

	end := min(m.windowStart+pickMaxRows, len(m.matches))
	visible := m.matches[m.windowStart:end]

	rows := make([]string, 0, pickMaxRows+2)
	rows = append(rows, top)
	for i, mt := range visible {
		rows = append(rows, m.row(mt, m.windowStart+i == m.cursor))
	}
	// Pad to a constant row count so the box height stays fixed whether the
	// filter narrows the list or the window isn't full.
	for pad := pickMaxRows - len(visible); pad > 0; pad-- {
		rows = append(rows, blank)
	}
	rows = append(rows, addModalBox.Render("╰"+strings.Repeat("─", pickInnerW)+"╯"))
	return rows
}

func (m addEntryModal) row(f domain.Food, selected bool) string {
	truncatedName := ansi.Truncate(f.Name, pickColName, "…")
	kcal := f.Calories.ToStringWithUnit(units.Kcal)
	macros := fmt.Sprintf("%sp / %sc / %sf",
		f.Protein.ToString(), f.Carbs.ToString(), f.Fat.ToString())
	if selected {
		body := lg.JoinHorizontal(lg.Top,
			addSelCursor.Width(pickColCur).Render("▸ "),
			addSelName.Width(pickColName).Render(truncatedName),
			addSelKcal.Width(pickColKcal).Align(lg.Right).Render(kcal),
			addSelDesc.Width(pickColGap).Render(""),
			addSelDesc.Width(pickColMacro).Align(lg.Right).Render(macros),
			addSelDesc.Width(pickColPad).Render(""),
		)
		return lg.JoinHorizontal(lg.Top, addBarSel.Render("│"), body, addModalBox.Render("│"))
	}
	body := lg.JoinHorizontal(lg.Top,
		addPanelFill.Width(pickColCur).Render(""),
		addRowName.Width(pickColName).Render(truncatedName),
		addRowKcal.Width(pickColKcal).Align(lg.Right).Render(kcal),
		addPanelFill.Width(pickColGap).Render(""),
		addRowDesc.Width(pickColMacro).Align(lg.Right).Render(macros),
		addPanelFill.Width(pickColPad).Render(""),
	)
	return lg.JoinHorizontal(lg.Top, addModalBox.Render("│"), body, addModalBox.Render("│"))
}

// modalNameMax caps food names shown on a single line in modals — the selected
// line here, the edit-entry subtitle, and the delete-confirm item — so a long
// name can't push the panel past the terminal width. Tables truncate to their
// own column width instead.
const modalNameMax = 40

func (m addEntryModal) selectedLine(f domain.Food) string {
	dot := addDot.Render("  ·  ")
	return lg.JoinHorizontal(lg.Top,
		addSelLabel.Render("selected:  "),
		addSelValName.Render(ansi.Truncate(f.Name, modalNameMax, "…")), dot,
		addSelKcalVal.Render(f.Calories.ToString()+" kcal/100g"), dot,
		addMacroVal.Render(fmt.Sprintf("%sp / %sc / %sf",
			f.Protein.ToString(), f.Carbs.ToString(), f.Fat.ToString())),
	)
}
