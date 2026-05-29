package tui

import (
	"context"
	"fmt"
	"image/color"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/rafael-takahashi/boba/db"
	"github.com/rafael-takahashi/boba/food"
	"github.com/rafael-takahashi/boba/units"
)

const maxSearchLength = 64

type foodModel struct {
	store        *db.Store
	allFoods     []food.Food
	visibleFoods []food.Food
	cursor       int
	windowStart  int
	contentH     int
	contentW     int
	searchQuery  string
	form         *foodFormModel
	loadErr      error
}

type foodsLoadedMsg struct {
	foods []food.Food
	err   error
}

func newFoodModel(store *db.Store) foodModel {
	return foodModel{store: store}
}

func (m foodModel) Init() tea.Cmd {
	return m.loadFoods()
}

func (m foodModel) Update(msg tea.Msg) (foodModel, tea.Cmd) {
	if m.form != nil {
		switch msg := msg.(type) {
		case dismissFormMsg:
			m.form = nil
			return m, nil
		case foodSavedMsg:
			if msg.err == nil {
				m.form = nil
				return m, m.loadFoods()
			}
			f, cmd := m.form.Update(msg)
			m.form = &f
			return m, cmd
		}
		f, cmd := m.form.Update(msg)
		m.form = &f
		return m, cmd
	}

	switch msg := msg.(type) {
	case contentSizeMsg:
		m.contentH = msg.height
		m.contentW = msg.width
	case foodsLoadedMsg:
		m.allFoods = msg.foods
		m.loadErr = msg.err
		m.refresh()
	case foodDeleteRequestedMsg:
		id := msg.id
		store := m.store
		return m, func() tea.Msg {
			// Reload regardless so the list reflects reality; a failed delete
			// leaves the row in place and surfaces its error inline.
			derr := store.DeleteFood(context.Background(), id)
			rows, lerr := store.ListFoods(context.Background())
			err := lerr
			if lerr != nil {
				err = fmt.Errorf("loading foods: %w", lerr)
			}
			if derr != nil {
				err = fmt.Errorf("deleting food: %w", derr)
			}
			return foodsLoadedMsg{foods: rows, err: err}
		}
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+a":
			form := newFoodForm(m.store, nil)
			m.form = &form
			return m, m.form.Init()
		case "ctrl+e":
			if m.cursor < 0 || m.cursor >= len(m.visibleFoods) {
				return m, nil
			}
			selected := m.visibleFoods[m.cursor]
			form := newFoodForm(m.store, &selected)
			m.form = &form
			return m, m.form.Init()
		case "ctrl+d":
			if m.cursor < 0 || m.cursor >= len(m.visibleFoods) {
				return m, nil
			}
			selected := m.visibleFoods[m.cursor]
			confirm := Confirm{
				Prompt:    "Delete food",
				ItemName:  selected.Name,
				OnConfirm: foodDeleteRequestedMsg{id: selected.ID, name: selected.Name},
			}
			return m, func() tea.Msg { return openModalMsg{modal: confirm} }
		case "ctrl+o":
			return m, func() tea.Msg { return openImportRequestedMsg{} }
		case "esc":
			return m, func() tea.Msg { return backToDashboardMsg{} }
		case "up":
			if m.cursor > 0 {
				m.cursor--
			} else {
				m.cursor = len(m.visibleFoods) - 1
			}
			m.windowStart = windowStart(m.cursor, m.windowStart, m.windowSize())
			return m, nil
		case "down":
			if m.cursor < len(m.visibleFoods)-1 {
				m.cursor++
			} else {
				m.cursor = 0
			}
			m.windowStart = windowStart(m.cursor, m.windowStart, m.windowSize())
			return m, nil
		case "backspace":
			if len(m.searchQuery) > 0 {
				m.searchQuery = m.searchQuery[:len(m.searchQuery)-1]
				m.refresh()
			}
			return m, nil
		default:
			if len(m.searchQuery) > maxSearchLength {
				return m, nil
			}
			s := msg.String()
			if s == "space" {
				m.searchQuery += " "
				m.refresh()
			} else if utf8.RuneCountInString(s) == 1 {
				m.searchQuery += s
				m.refresh()
			}
			return m, nil
		}
	}

	return m, nil
}

func (m foodModel) View() string {
	if m.form != nil {
		return m.form.View()
	}
	if len(m.allFoods) == 0 && m.loadErr == nil {
		return dashRowMuted.Render("No foods yet.")
	}

	return m.frame(m.renderFoodTable(m.foodRows()))
}

// frame wraps the fixed foods chrome (search row, preview panel) around a
// rendered food table. Calling it with an empty data region —
// m.renderFoodTable(nil) — yields the fixed-chrome height that windowSize
// measures against, so the scroll window stays in sync with what's drawn.
// loadErr, when set, renders as an inline notice below the panel so a failed
// load or delete is visible without replacing the whole view.
func (m foodModel) frame(table string) string {
	parts := []string{
		m.renderSearchRow(),
		"",
		table,
		"",
		m.renderPreview(),
	}
	if m.loadErr != nil {
		parts = append(parts, "", formErrorStyle.Render(m.loadErr.Error()))
	}
	return lg.JoinVertical(lg.Left, parts...)
}

func (m foodModel) renderSearchRow() string {
	count := searchCountStyle.Render(fmt.Sprintf("· %d items", len(m.allFoods)))
	if m.searchQuery != "" {
		count = searchCountStyle.Render(fmt.Sprintf("filtered · %d / %d", len(m.visibleFoods), len(m.allFoods)))
	}
	return lg.JoinHorizontal(lg.Top,
		searchLabelStyle.Render("Search:"), "  ",
		searchPromptStyle.Render("/"), " ",
		searchQueryStyle.Render(m.searchQuery),
		"   ",
		count,
	)
}

const (
	foodColName = 30
	foodColKcal = 17
	foodColPro  = 13
	foodColCar  = 13
	foodColFat  = 12
	// Columns are inset 2 cols inside the rule on each side, so the rule runs
	// 4 cols wider than the column block.
	foodColIndent = "    "
)

// renderFoodTable draws the header rows followed by the given data region. The
// data rows are produced by foodRows (windowed + padded). Passing nil renders
// just the header frame, which frame uses to measure fixed-chrome height.
func (m foodModel) renderFoodTable(dataRows []string) string {
	const tableW = foodColName + foodColKcal + foodColPro + foodColCar + foodColFat
	rule := entrySepStyle.Render("  " + strings.Repeat("─", tableW+4))

	header := lg.JoinHorizontal(lg.Top,
		foodColIndent,
		entryHeaderStyle.Width(foodColName).Render("Name"),
		entryHeaderStyle.Align(lg.Right).Width(foodColKcal).Render("kcal/100g"),
		entryHeaderStyle.Align(lg.Right).Width(foodColPro).Render("Protein"),
		entryHeaderStyle.Align(lg.Right).Width(foodColCar).Render("Carbs"),
		entryHeaderStyle.Align(lg.Right).Width(foodColFat).Render("Fat"),
	)

	rows := append([]string{rule, header, rule}, dataRows...)
	return lg.JoinVertical(lg.Left, rows...)
}

// foodRows renders the visible slice of foods as table rows, padded with blank
// rows to a constant window height so the preview panel stays pinned to the
// bottom regardless of how many foods match.
func (m foodModel) foodRows() []string {
	size := m.windowSize()
	start := m.windowStart
	end := min(start+size, len(m.visibleFoods))
	visible := m.visibleFoods[start:end]

	rows := make([]string, 0, size)
	for i, f := range visible {
		cal := f.Calories.ToStringWithUnit(units.Kcal)
		pro := f.Protein.ToStringWithUnit(units.Gram)
		car := f.Carbs.ToStringWithUnit(units.Gram)
		fat := f.Fat.ToStringWithUnit(units.Gram)

		if start+i == m.cursor {
			row := lg.JoinHorizontal(lg.Top,
				entrySelCursor.Render("  ▸ "),
				entrySelNameStyle.Width(foodColName).Render(f.Name),
				entrySelKcalStyle.Align(lg.Right).Width(foodColKcal).Render(cal),
				entrySelCellStyle.Align(lg.Right).Width(foodColPro).Render(pro),
				entrySelCellStyle.Align(lg.Right).Width(foodColCar).Render(car),
				entrySelCellStyle.Align(lg.Right).Width(foodColFat).Render(fat),
			)
			rows = append(rows, row)
			continue
		}
		row := lg.JoinHorizontal(lg.Top,
			foodColIndent,
			entryRowFgStyle.Width(foodColName).Render(f.Name),
			entryRowFgStyle.Align(lg.Right).Width(foodColKcal).Render(cal),
			entryRowFgStyle.Align(lg.Right).Width(foodColPro).Render(pro),
			entryRowFgStyle.Align(lg.Right).Width(foodColCar).Render(car),
			entryRowFgStyle.Align(lg.Right).Width(foodColFat).Render(fat),
		)
		rows = append(rows, row)
	}
	for pad := size - len(visible); pad > 0; pad-- {
		rows = append(rows, "")
	}
	return rows
}

// renderPreview draws the bottom panel for the food under the cursor: a labeled
// rule, the name + "per 100g" line, and proportional macro bars. created/edits
// from the design mockup are omitted — food.Food carries no such fields yet.
func (m foodModel) renderPreview() string {
	width := max(m.contentW, 20)
	const label = " preview "
	dashes := max(width-lg.Width(label)-2, 0)
	rule := entrySepStyle.Render("─ ") +
		previewRuleLabel.Render("preview") +
		entrySepStyle.Render(" "+strings.Repeat("─", dashes))

	if m.cursor < 0 || m.cursor >= len(m.visibleFoods) {
		return rule
	}
	f := m.visibleFoods[m.cursor]

	name := previewNameStyle.Render(f.Name)
	per := previewMetaStyle.Render("per 100g")

	bars := lg.JoinHorizontal(lg.Top,
		macroPreviewBar(f.Protein, "protein", colorProtein),
		previewMetaStyle.Render("   ·   "),
		macroPreviewBar(f.Carbs, "carbs", colorCarbs),
		previewMetaStyle.Render("   ·   "),
		macroPreviewBar(f.Fat, "fat", colorFat),
	)

	return lg.JoinVertical(lg.Left, rule, "", name, per, "", bars)
}

// macroPreviewBar renders a single inline bar (≈1 char per gram) followed by the
// gram value, e.g. "█████ 31g protein". A zero value shows a short empty stub.
func macroPreviewBar(t units.Tenths, label string, c color.Color) string {
	grams := int(t) / 10
	var bar string
	if grams <= 0 {
		bar = previewBarEmpty.Render(strings.Repeat("░", 4))
	} else {
		bar = lg.NewStyle().Foreground(c).Render(strings.Repeat("█", min(grams, 40)))
	}
	val := previewValueStyle.Render(fmt.Sprintf(" %dg %s", grams, label))
	return lg.JoinHorizontal(lg.Top, bar, val)
}

// windowSize is the number of food rows that fit in the scroll window, derived
// by measuring the rendered fixed chrome (search row, table header, preview)
// and subtracting from the content height — so changing a chrome row can't
// silently desync the window the way a hand-counted constant would.
func (m foodModel) windowSize() int {
	chromeH := lg.Height(m.frame(m.renderFoodTable(nil)))
	return max(1, m.contentH-chromeH)
}

const searchPrefix = "Search:   / "

func (m foodModel) Cursor() *tea.Cursor {
	if m.form != nil {
		return m.form.Cursor()
	}
	x := lg.Width(searchPrefix) + lg.Width(m.searchQuery) - 1
	return tea.NewCursor(contentOriginX+x, contentOriginY)
}

func (m foodModel) Chrome() Chrome {
	if m.form != nil {
		return m.form.Chrome()
	}
	left := chromeTitleStyle.Render("Foods") +
		chromeBorderStyle.Render(" · ") +
		chromeSubtitleStyle.Render("local library")
	right := chromeRightStyle.Render(fmt.Sprintf("%d items", len(m.allFoods)))
	return Chrome{Left: left, Right: right}
}

func (m foodModel) Keybindings() []KeyHint {
	if m.form != nil {
		return m.form.Keybindings()
	}
	return []KeyHint{
		{Key: "ctrl+a", Label: "add"},
		{Key: "ctrl+e", Label: "edit"},
		{Key: "ctrl+d", Label: "delete"},
		{Key: "ctrl+o", Label: "import from open food facts"},
		{Key: "↑/↓", Label: "move"},
		{Key: "esc", Label: "back"},
	}
}

func (m foodModel) loadFoods() tea.Cmd {
	return func() tea.Msg {
		rows, err := m.store.ListFoods(context.Background())
		if err != nil {
			err = fmt.Errorf("loading foods: %w", err)
		}
		return foodsLoadedMsg{foods: rows, err: err}
	}
}

func (m *foodModel) refresh() {
	var filtered []food.Food

	normalizedSearch := strings.ToLower(m.searchQuery)

	if normalizedSearch == "" {
		filtered = m.allFoods
	} else {
		for _, f := range m.allFoods {
			if strings.Contains(strings.ToLower(f.Name), normalizedSearch) {
				filtered = append(filtered, f)
			}
		}
	}

	m.visibleFoods = filtered
	m.cursor = 0
	m.windowStart = 0
}
