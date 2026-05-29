package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/rafael-takahashi/boba/config"
	"github.com/rafael-takahashi/boba/units"
)

type stubEntry struct {
	when     time.Time
	food     string
	grams    units.Tenths
	calories units.Tenths
	protein  units.Tenths
	carbs    units.Tenths
	fat      units.Tenths
}

type dashboardModel struct {
	viewedDate  time.Time
	targets     config.Targets
	contentH    int
	contentW    int
	entries     []stubEntry
	cursor      int
	windowStart int
}

// dateChangedMsg is emitted on h/l/t for a future entries store to listen on.
type dateChangedMsg struct{ date time.Time }

func newDashboard(targets config.Targets) dashboardModel {
	return dashboardModel{
		viewedDate: time.Now(),
		targets:    targets,
		entries:    stubEntries(),
	}
}

func stubEntries() []stubEntry {
	day := time.Now()
	at := func(h, m int) time.Time { return time.Date(day.Year(), day.Month(), day.Day(), h, m, 0, 0, time.Local) }
	return []stubEntry{
		{when: at(7, 42), food: "Oats, 80g", grams: 800, calories: 2960, protein: 80, carbs: 540, fat: 50},
		{when: at(12, 15), food: "Rice, white, 200g", grams: 2000, calories: 2600, protein: 54, carbs: 560, fat: 6},
		{when: at(13, 1), food: "Chicken breast, 150g", grams: 1500, calories: 2470, protein: 465, carbs: 0, fat: 60},
		{when: at(16, 30), food: "Greek yogurt, 200g", grams: 2000, calories: 1180, protein: 170, carbs: 90, fat: 30},
	}
}

func (m dashboardModel) Init() tea.Cmd { return nil }

func (m dashboardModel) Update(msg tea.Msg) (dashboardModel, tea.Cmd) {
	switch msg := msg.(type) {
	case contentSizeMsg:
		m.contentH = msg.height
		m.contentW = msg.width
	case entryGramsEditedMsg:
		if msg.index >= 0 && msg.index < len(m.entries) {
			m.entries[msg.index] = rescaleEntry(m.entries[msg.index], msg.grams)
		}
	case tea.KeyPressMsg:
		switch msg.String() {
		case "left":
			m.viewedDate = m.viewedDate.AddDate(0, 0, -1)
			return m, func() tea.Msg { return dateChangedMsg{date: m.viewedDate} }
		case "right":
			m.viewedDate = m.viewedDate.AddDate(0, 0, 1)
			return m, func() tea.Msg { return dateChangedMsg{date: m.viewedDate} }
		case "t":
			m.viewedDate = time.Now()
			return m, func() tea.Msg { return dateChangedMsg{date: m.viewedDate} }
		case "ctrl+e":
			if m.cursor < 0 || m.cursor >= len(m.entries) {
				return m, nil
			}
			e := m.entries[m.cursor]
			modal := newEditGramsModal(m.cursor, e.food, e.grams)
			return m, func() tea.Msg { return openModalMsg{modal: modal} }
		case "down":
			if m.cursor < len(m.entries)-1 {
				m.cursor++
			} else {
				m.cursor = 0
			}
			m.windowStart = windowStart(m.cursor, m.windowStart, m.windowSize())
		case "up":
			if m.cursor > 0 {
				m.cursor--
			} else {
				m.cursor = len(m.entries) - 1
			}
			m.windowStart = windowStart(m.cursor, m.windowStart, m.windowSize())
		}
	}
	return m, nil
}

func (m dashboardModel) View() string {
	visible, start := m.windowedEntries()
	return m.frame(m.renderEntries(visible, start))
}

// frame wraps the fixed dashboard chrome (macro bars, headers, totals line)
// around a rendered entries table. Calling it with an empty table —
// m.renderEntries(nil, 0) — yields the fixed-chrome height that windowSize
// measures against, so the scroll window can never drift out of sync with the
// rows actually drawn here.
func (m dashboardModel) frame(table string) string {
	macroTitle := dashSectionTitle.Render("today's macros")

	totals := m.totals()
	bars := renderMacroBars([]macroRowInput{
		{label: "Calories", current: totals.calories, target: m.targets.Calories, unit: units.Kcal, color: colorCalories},
		{label: "Protein", current: totals.protein, target: m.targets.Protein, unit: units.Gram, color: colorProtein},
		{label: "Carbs", current: totals.carbs, target: m.targets.Carbs, unit: units.Gram, color: colorCarbs},
		{label: "Fat", current: totals.fat, target: m.targets.Fat, unit: units.Gram, color: colorFat},
	})

	remaining := dashRowMuted.Render("remaining today  ·  ") +
		dashSummaryValue.Render(fmt.Sprintf("%s kcal", (m.targets.Calories-totals.calories).ToString())) +
		dashSummaryLabel.Render("  ·  ") +
		dashSummaryValue.Render(fmt.Sprintf("%s g protein", (m.targets.Protein-totals.protein).ToString())) +
		dashSummaryLabel.Render("  ·  ") +
		dashSummaryValue.Render(fmt.Sprintf("%s g carbs", (m.targets.Carbs-totals.carbs).ToString())) +
		dashSummaryLabel.Render("  ·  ") +
		dashSummaryValue.Render(fmt.Sprintf("%s g fat", (m.targets.Fat-totals.fat).ToString()))

	return lg.JoinVertical(
		lg.Left,
		macroTitle,
		"",
		bars,
		"",
		m.renderEntriesHeader(),
		"",
		table,
		"",
		remaining,
	)
}

// windowedEntries returns the slice of entries currently visible in the scroll
// window plus its start offset (needed to map row index back to the cursor).
func (m dashboardModel) windowedEntries() (visible []stubEntry, start int) {
	start = m.windowStart
	end := min(start+m.windowSize(), len(m.entries))
	return m.entries[start:end], start
}

// renderEntriesHeader draws the labeled rule that separates the macro bars from
// the entries table: "─ entries · N today ────…" filling the content width, the
// same pattern as food.go's preview header.
func (m dashboardModel) renderEntriesHeader() string {
	label := dashSectionTitle.Render("entries") +
		dashRowMuted.Render(fmt.Sprintf(" · %d today", len(m.entries)))
	width := max(m.contentW, 20)
	dashes := max(width-lg.Width(label)-3, 0)
	return entrySepStyle.Render("─ ") + label +
		entrySepStyle.Render(" "+strings.Repeat("─", dashes))
}

// renderEntries draws the entries table for the given already-windowed slice.
// start is the slice's offset into m.entries, used to test each row against the
// cursor. Passing (nil, 0) renders just the table frame (header + total rows),
// which frame uses to measure fixed-chrome height.
func (m dashboardModel) renderEntries(visible []stubEntry, start int) string {
	const (
		wTime    = 7
		wFood    = 26
		wKcal    = 12
		wProtein = 11
		wCarbs   = 11
		wFat     = 10
	)

	const sepWidth = wTime + wFood + wKcal + wProtein + wCarbs + wFat
	rule := "  " + entrySepStyle.Render(strings.Repeat("─", sepWidth))

	header := lg.JoinHorizontal(lg.Top,
		"  ",
		entryHeaderStyle.Width(wTime).Render("time"),
		entryHeaderStyle.Width(wFood).Render("food"),
		entryHeaderStyle.Align(lg.Right).Width(wKcal).Render("calories"),
		entryHeaderStyle.Align(lg.Right).Width(wProtein).Render("protein"),
		entryHeaderStyle.Align(lg.Right).Width(wCarbs).Render("carbs"),
		entryHeaderStyle.Align(lg.Right).Width(wFat).Render("fat"),
	)

	rows := make([]string, 0, len(visible)+5)
	rows = append(rows, rule, header, rule)
	for i, e := range visible {
		timeStr := e.when.Format("15:04")
		kcal := e.calories.ToStringWithUnit(units.Kcal)
		pro := e.protein.ToStringWithUnit(units.Gram)
		car := e.carbs.ToStringWithUnit(units.Gram)
		fat := e.fat.ToStringWithUnit(units.Gram)

		if start+i == m.cursor {
			row := lg.JoinHorizontal(lg.Top,
				entrySelCursor.Render("│▸"),
				entrySelCellStyle.Width(wTime).Render(timeStr),
				entrySelNameStyle.Width(wFood).Render(e.food),
				entrySelCellStyle.Align(lg.Right).Width(wKcal).Render(kcal),
				entrySelCellStyle.Align(lg.Right).Width(wProtein).Render(pro),
				entrySelCellStyle.Align(lg.Right).Width(wCarbs).Render(car),
				entrySelCellStyle.Align(lg.Right).Width(wFat).Render(fat),
			)
			rows = append(rows, row)
			continue
		}
		row := lg.JoinHorizontal(lg.Top,
			"  ",
			entryRowMuteStyle.Width(wTime).Render(timeStr),
			entryRowStyle.Width(wFood).Render(e.food),
			entryRowStyle.Align(lg.Right).Width(wKcal).Render(kcal),
			entryRowStyle.Align(lg.Right).Width(wProtein).Render(pro),
			entryRowStyle.Align(lg.Right).Width(wCarbs).Render(car),
			entryRowStyle.Align(lg.Right).Width(wFat).Render(fat),
		)
		rows = append(rows, row)
	}

	rows = append(rows, rule)

	totals := m.totals()
	rightTotal := entryTotalValue.Align(lg.Right)
	totalRow := lg.JoinHorizontal(lg.Top,
		"  ",
		entryTotalLabel.Width(wTime+wFood).Render("total"),
		rightTotal.Width(wKcal).Render(totals.calories.ToStringWithUnit(units.Kcal)),
		rightTotal.Width(wProtein).Render(totals.protein.ToStringWithUnit(units.Gram)),
		rightTotal.Width(wCarbs).Render(totals.carbs.ToStringWithUnit(units.Gram)),
		rightTotal.Width(wFat).Render(totals.fat.ToStringWithUnit(units.Gram)),
	)
	rows = append(rows, totalRow)

	return lg.JoinVertical(lg.Left, rows...)
}

// rescaleEntry sets e's grams to newGrams and scales its calorie/macro totals
// proportionally (old × newGrams / oldGrams). A zero old grams can't be scaled,
// so only the grams value is updated. int64 math avoids overflow before the cast
// back to Tenths (int).
func rescaleEntry(e stubEntry, newGrams units.Tenths) stubEntry {
	if e.grams <= 0 {
		e.grams = newGrams
		return e
	}
	scale := func(v units.Tenths) units.Tenths {
		return units.Tenths(int64(v) * int64(newGrams) / int64(e.grams))
	}
	e.calories = scale(e.calories)
	e.protein = scale(e.protein)
	e.carbs = scale(e.carbs)
	e.fat = scale(e.fat)
	e.grams = newGrams
	return e
}

type macroTotals struct {
	calories, protein, carbs, fat units.Tenths
}

func (m dashboardModel) totals() macroTotals {
	var t macroTotals
	for _, e := range m.entries {
		t.calories += e.calories
		t.protein += e.protein
		t.carbs += e.carbs
		t.fat += e.fat
	}
	return t
}

func (m dashboardModel) Chrome() Chrome {
	return brandChrome(m.viewedDate)
}

func (m dashboardModel) Keybindings() []KeyHint {
	return []KeyHint{
		{Key: "ctrl+a", Label: "add"},
		{Key: "ctrl+e", Label: "edit"},
		{Key: "ctrl+d", Label: "delete"},
		{Key: "ctrl+f", Label: "foods"},
		{Key: "↑/↓", Label: "move"},
		{Key: "←→", Label: "date"},
	}
}

func (m dashboardModel) Cursor() *tea.Cursor { return nil }

// windowSize is the number of entry rows that fit in the scroll window. It's
// derived by measuring the rendered fixed chrome (everything but the data rows)
// and subtracting from the content height, so adding or removing a chrome row
// can't silently desync the window the way a hand-counted constant would.
func (m dashboardModel) windowSize() int {
	chromeH := lg.Height(m.frame(m.renderEntries(nil, 0)))
	return max(1, m.contentH-chromeH)
}
