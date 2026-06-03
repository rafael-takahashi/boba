package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/rafael-takahashi/boba/config"
	"github.com/rafael-takahashi/boba/domain"
	"github.com/rafael-takahashi/boba/units"
)

type entryStore interface {
	ListEntries(ctx context.Context, from, to time.Time) ([]domain.Entry, error)
	UpdateEntry(ctx context.Context, id int64, grams units.Tenths) error
	DeleteEntry(ctx context.Context, id int64) error
}

type dateChangedMsg struct{ date time.Time }

type entriesLoadedMsg struct {
	entries []domain.Entry
	err     error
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

func newDashboard(store entryStore, targets config.Targets) dashboardModel {
	return dashboardModel{
		viewedDate: time.Now(),
		store:      store,
		targets:    targets,
	}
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
		case "e":
			if m.cursor < 0 || m.cursor >= len(m.entries) {
				return m, nil
			}
			e := m.entries[m.cursor]
			modal := newEditGramsModal(m.store, e.ID, e.Food.Name, e.Grams)
			return m, func() tea.Msg { return openModalMsg{modal: modal} }
		case "d":
			if m.cursor < 0 || m.cursor >= len(m.entries) {
				return m, nil
			}
			selected := m.entries[m.cursor]
			confirm := Confirm{
				Prompt:    "Delete entry",
				ItemName:  ansi.Truncate(selected.Food.Name, modalNameMax, "…"),
				OnConfirm: entryDeleteRequestedMsg{id: selected.ID},
			}
			return m, func() tea.Msg { return openModalMsg{modal: confirm} }
		case "down":
			if len(m.entries) == 0 {
				return m, nil
			}
			if m.cursor < len(m.entries)-1 {
				m.cursor++
			} else {
				m.cursor = 0
			}
			m.windowStart = windowStart(m.cursor, m.windowStart, m.windowSize())
		case "up":
			if len(m.entries) == 0 {
				return m, nil
			}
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

func (m dashboardModel) Chrome() Chrome {
	return brandChrome(m.viewedDate)
}

func (m dashboardModel) Cursor() *tea.Cursor { return nil }

func (m dashboardModel) Keybindings() []KeyHint {
	return []KeyHint{
		{Key: "a", Label: "add"},
		{Key: "e", Label: "edit"},
		{Key: "d", Label: "delete"},
		{Key: "f", Label: "foods"},
		{Key: "↑/↓", Label: "move"},
		{Key: "←→", Label: "date"},
		{Key: "t", Label: "return to today"},
	}
}

// --- helpers ---

func dayBounds(t time.Time) (from, to time.Time) {
	y, mo, d := t.Date()
	from = time.Date(y, mo, d, 0, 0, 0, 0, t.Location())
	return from, from.AddDate(0, 0, 1)
}

func (m dashboardModel) frame(table string) string {
	macroTitle := dashSectionTitle.Render(m.viewedDate.Format("Monday") + "'s macros")

	totals := m.totals()
	bars := renderMacroBars([]macroRowInput{
		{label: "Calories", current: totals.calories,
			target: m.targets.Calories, unit: units.Kcal, color: colorCalories},
		{label: "Protein", current: totals.protein,
			target: m.targets.Protein, unit: units.Gram, color: colorProtein},
		{label: "Carbs", current: totals.carbs,
			target: m.targets.Carbs, unit: units.Gram, color: colorCarbs},
		{label: "Fat", current: totals.fat,
			target: m.targets.Fat, unit: units.Gram, color: colorFat},
	})

	remCal := (m.targets.Calories - totals.calories).ToString()
	remPro := (m.targets.Protein - totals.protein).ToString()
	remCar := (m.targets.Carbs - totals.carbs).ToString()
	remFat := (m.targets.Fat - totals.fat).ToString()
	remaining := dashRowMuted.Render("remaining  ·  ") +
		dashSummaryValue.Render(remCal+" kcal") +
		dashSummaryLabel.Render("  ·  ") +
		dashSummaryValue.Render(remPro+" g protein") +
		dashSummaryLabel.Render("  ·  ") +
		dashSummaryValue.Render(remCar+" g carbs") +
		dashSummaryLabel.Render("  ·  ") +
		dashSummaryValue.Render(remFat+" g fat")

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

func pluralize(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func (m dashboardModel) renderEntriesHeader() string {
	label := dashSectionTitle.Render(
		fmt.Sprintf("%d %s", len(m.entries), pluralize(len(m.entries), "entry", "entries")))
	width := max(m.contentW, 20)
	dashes := max(width-lg.Width(label)-3, 0)
	return entrySepStyle.Render("─ ") + label +
		entrySepStyle.Render(" "+strings.Repeat("─", dashes))
}

func (m dashboardModel) renderEntries(visible []domain.Entry, start int) string {
	const (
		wTime    = 8
		wFood    = 70
		wKcal    = 12
		wProtein = 12
		wCarbs   = 12
		wFat     = 12
	)

	const sepWidth = wTime + wFood + wKcal + wProtein + wCarbs + wFat
	rule := "  " + entrySepStyle.Render(strings.Repeat("─", sepWidth))

	header := lg.JoinHorizontal(lg.Top,
		"  ",
		entryHeaderStyle.Width(wTime).Render("Time"),
		entryHeaderStyle.Width(wFood).Render("Food"),
		entryHeaderStyle.Align(lg.Right).Width(wKcal).Render("Calories"),
		entryHeaderStyle.Align(lg.Right).Width(wProtein).Render("Protein"),
		entryHeaderStyle.Align(lg.Right).Width(wCarbs).Render("Carbs"),
		entryHeaderStyle.Align(lg.Right).Width(wFat).Render("Fat"),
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
		// Truncate only the name, reserving room for ", <grams>" so the amount
		// stays visible no matter how long the food name is.
		suffix := ", " + e.Grams.ToStringWithUnit(units.Gram)
		food := ansi.Truncate(e.Food.Name, max(wFood-lg.Width(suffix), 1), "…") + suffix

		if start+i == m.cursor {
			row := lg.JoinHorizontal(lg.Top,
				entrySelCursor.Render("│▸"),
				entrySelCellStyle.Width(wTime).Render(timeStr),
				entrySelNameStyle.Width(wFood).Render(food),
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
			entryRowStyle.Width(wFood).Render(food),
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

type macroTotals struct {
	calories, protein, carbs, fat units.Tenths
}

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

func (m dashboardModel) windowSize() int {
	chromeH := lg.Height(m.frame(m.renderEntries(nil, 0)))
	return max(1, m.contentH-chromeH)
}
