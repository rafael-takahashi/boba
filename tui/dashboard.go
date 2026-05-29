package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/rafael-takahashi/boba/config"
	"github.com/rafael-takahashi/boba/domain"
	"github.com/rafael-takahashi/boba/units"
)

type entryStore interface {
	ListEntries(ctx context.Context, from, to time.Time) ([]domain.Entry, error)
	DeleteEntry(ctx context.Context, id int64) error
}

type dashboardModel struct {
	store       entryStore
	viewedDate  time.Time
	targets     config.Targets
	contentH    int
	contentW    int
	entries     []domain.Entry
	cursor      int
	windowStart int
	loadErr     error
}

// dateChangedMsg is emitted on left/right/t; the dashboard reloads the day's
// entries when it sees one.
type dateChangedMsg struct{ date time.Time }

// entriesLoadedMsg carries the result of a ListEntries call — the initial load,
// a date change, or a reload after delete.
type entriesLoadedMsg struct {
	entries []domain.Entry
	err     error
}

func newDashboard(store entryStore, targets config.Targets) dashboardModel {
	return dashboardModel{
		viewedDate: time.Now(),
		store:      store,
		targets:    targets,
	}
}

// dayBounds returns the half-open range [00:00, next 00:00) for t's calendar day
// in t's own location, matching the exclusive upper bound (created_at < ?) in
// ListEntries so every instant of the day is counted exactly once.
func dayBounds(t time.Time) (from, to time.Time) {
	y, mo, d := t.Date()
	from = time.Date(y, mo, d, 0, 0, 0, 0, t.Location())
	return from, from.AddDate(0, 0, 1)
}

func (m dashboardModel) loadEntries() tea.Cmd {
	from, to := dayBounds(m.viewedDate)
	store := m.store
	return func() tea.Msg {
		entries, err := store.ListEntries(context.Background(), from, to)
		if err != nil {
			err = fmt.Errorf("loading entries: %w", err)
		}
		return entriesLoadedMsg{entries: entries, err: err}
	}
}

func (m dashboardModel) Init() tea.Cmd { return m.loadEntries() }

func (m dashboardModel) Update(msg tea.Msg) (dashboardModel, tea.Cmd) {
	switch msg := msg.(type) {
	case contentSizeMsg:
		m.contentH = msg.height
		m.contentW = msg.width
	case entriesLoadedMsg:
		m.entries = msg.entries
		m.loadErr = msg.err
		m.cursor = 0
		m.windowStart = 0
	case dateChangedMsg:
		return m, m.loadEntries()
	case entryDeleteRequestedMsg:
		id := msg.id
		from, to := dayBounds(m.viewedDate)
		store := m.store
		return m, func() tea.Msg {
			// Reload regardless so the list reflects reality; a failed delete
			// leaves the row in place and surfaces its error inline.
			derr := store.DeleteEntry(context.Background(), id)
			entries, lerr := store.ListEntries(context.Background(), from, to)
			err := lerr
			if lerr != nil {
				err = fmt.Errorf("loading entries: %w", lerr)
			}
			if derr != nil {
				err = fmt.Errorf("deleting entry: %w", derr)
			}
			return entriesLoadedMsg{entries: entries, err: err}
		}
	case entryGramsEditedMsg:
		if msg.index >= 0 && msg.index < len(m.entries) {
			m.entries[msg.index].Grams = msg.grams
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
			modal := newEditGramsModal(m.cursor, e.Food.Name, e.Grams)
			return m, func() tea.Msg { return openModalMsg{modal: modal} }
		case "ctrl+d":
			if m.cursor < 0 || m.cursor >= len(m.entries) {
				return m, nil
			}
			selected := m.entries[m.cursor]
			confirm := Confirm{
				Prompt:    "Delete entry",
				ItemName:  selected.Food.Name,
				OnConfirm: entryDeleteRequestedMsg{id: selected.ID},
			}
			return m, func() tea.Msg { return openModalMsg{modal: confirm} }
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

	parts := []string{
		macroTitle,
		"",
		bars,
		"",
		m.renderEntriesHeader(),
		"",
		table,
		"",
		remaining,
	}
	if m.loadErr != nil {
		parts = append(parts, "", formErrorStyle.Render(m.loadErr.Error()))
	}
	return lg.JoinVertical(lg.Left, parts...)
}

// windowedEntries returns the slice of entries currently visible in the scroll
// window plus its start offset (needed to map row index back to the cursor).
func (m dashboardModel) windowedEntries() (visible []domain.Entry, start int) {
	start = m.windowStart
	end := min(start+m.windowSize(), len(m.entries))
	return m.entries[start:end], start
}

func (m dashboardModel) renderEntriesHeader() string {
	label := dashSectionTitle.Render("entries") +
		dashRowMuted.Render(fmt.Sprintf(" · %d today", len(m.entries)))
	width := max(m.contentW, 20)
	dashes := max(width-lg.Width(label)-3, 0)
	return entrySepStyle.Render("─ ") + label +
		entrySepStyle.Render(" "+strings.Repeat("─", dashes))
}

func (m dashboardModel) renderEntries(visible []domain.Entry, start int) string {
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
		timeStr := e.CreatedAt.Format("15:04")
		t := entryTotals(e)
		kcal := t.calories.ToStringWithUnit(units.Kcal)
		pro := t.protein.ToStringWithUnit(units.Gram)
		car := t.carbs.ToStringWithUnit(units.Gram)
		fat := t.fat.ToStringWithUnit(units.Gram)

		if start+i == m.cursor {
			row := lg.JoinHorizontal(lg.Top,
				entrySelCursor.Render("│▸"),
				entrySelCellStyle.Width(wTime).Render(timeStr),
				entrySelNameStyle.Width(wFood).Render(e.Food.Name),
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
			entryRowStyle.Width(wFood).Render(e.Food.Name),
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

// entryTotals scales a food's per-100g calories/macros by the entry's grams.
// Food values are per-100g (tenths) and grams is in tenths of a gram, so the
// divisor is 1000: ÷10 to recover real grams, ÷100 for the per-100g basis.
// int64 math avoids overflow before the cast back to Tenths (int).
func entryTotals(e domain.Entry) macroTotals {
	scale := func(per100 units.Tenths) units.Tenths {
		return units.Tenths(int64(per100) * int64(e.Grams) / 1000)
	}
	return macroTotals{
		calories: scale(e.Food.Calories),
		protein:  scale(e.Food.Protein),
		carbs:    scale(e.Food.Carbs),
		fat:      scale(e.Food.Fat),
	}
}

type macroTotals struct {
	calories, protein, carbs, fat units.Tenths
}

func (m dashboardModel) totals() macroTotals {
	var t macroTotals
	for _, e := range m.entries {
		et := entryTotals(e)
		t.calories += et.calories
		t.protein += et.protein
		t.carbs += et.carbs
		t.fat += et.fat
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
