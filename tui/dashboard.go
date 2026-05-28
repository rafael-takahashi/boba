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
	viewedDate time.Time
	targets    config.Targets
	width      int
	height     int
	entries    []stubEntry
	cursor     int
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
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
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
		case "down", "j":
			if m.cursor < len(m.entries)-1 {
				m.cursor++
			}
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		}
	}
	return m, nil
}

func (m dashboardModel) View() string {
	macroTitle := dashSectionTitle.Render("today's macros")

	totals := m.totals()
	bars := renderMacroBars([]macroRowInput{
		{label: "Calories", current: totals.calories, target: m.targets.Calories, unit: units.Kcal, color: colorAmber3},
		{label: "Protein", current: totals.protein, target: m.targets.Protein, unit: units.Gram, color: colorAmber2},
		{label: "Carbs", current: totals.carbs, target: m.targets.Carbs, unit: units.Gram, color: colorSage},
		{label: "Fat", current: totals.fat, target: m.targets.Fat, unit: units.Gram, color: colorAmber},
	})

	entriesHeader := dashSectionTitle.Render("entries ") +
		dashRowMuted.Render(fmt.Sprintf("· %d today", len(m.entries)))

	entries := m.renderEntries()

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
		entriesHeader,
		"",
		entries,
		"",
		remaining,
	)
}

// renderEntries lays out the entries table with: column headers · rows ·
// faint separator · total row. The selected row gets the design's amber-
// cursor + cream-on-selbg styling.
func (m dashboardModel) renderEntries() string {
	const (
		wTime    = 7
		wFood    = 26
		wKcal    = 8
		wProtein = 9
		wCarbs   = 9
		wFat     = 8
	)

	header := lg.JoinHorizontal(lg.Top,
		"  ",
		entryHeaderStyle.Width(wTime).Render("time"),
		entryHeaderStyle.Width(wFood).Render("food"),
		entryHeaderStyle.Width(wKcal).Render("kcal"),
		entryHeaderStyle.Width(wProtein).Render("protein"),
		entryHeaderStyle.Width(wCarbs).Render("carbs"),
		entryHeaderStyle.Width(wFat).Render("fat"),
	)

	const maxVisible = 10
	visible := m.entries
	if len(visible) > maxVisible {
		visible = visible[:maxVisible]
	}

	rows := make([]string, 0, len(visible)+3)
	rows = append(rows, header)
	for i, e := range visible {
		timeStr := e.when.Format("15:04")
		kcal := e.calories.ToString()
		pro := e.protein.ToString() + " g"
		car := e.carbs.ToString() + " g"
		fat := e.fat.ToString() + " g"

		if i == m.cursor {
			row := lg.JoinHorizontal(lg.Top,
				entrySelCursor.Render("│▸"),
				entrySelCellStyle.Width(wTime).Render(timeStr),
				entrySelNameStyle.Width(wFood).Render(e.food),
				entrySelCellStyle.Width(wKcal).Render(kcal),
				entrySelCellStyle.Width(wProtein).Render(pro),
				entrySelCellStyle.Width(wCarbs).Render(car),
				entrySelCellStyle.Width(wFat).Render(fat),
			)
			rows = append(rows, row)
			continue
		}
		row := lg.JoinHorizontal(lg.Top,
			"  ",
			entryRowMuteStyle.Width(wTime).Render(timeStr),
			entryRowStyle.Width(wFood).Render(e.food),
			entryRowStyle.Width(wKcal).Render(kcal),
			entryRowStyle.Width(wProtein).Render(pro),
			entryRowStyle.Width(wCarbs).Render(car),
			entryRowStyle.Width(wFat).Render(fat),
		)
		rows = append(rows, row)
	}

	sepWidth := wTime + wFood + wKcal + wProtein + wCarbs + wFat
	rows = append(rows, "  "+entrySepStyle.Render(strings.Repeat("─", sepWidth)))

	totals := m.totals()
	totalRow := lg.JoinHorizontal(lg.Top,
		"  ",
		entryTotalLabel.Width(wTime+wFood).Render("total"),
		entryTotalValue.Width(wKcal).Render(totals.calories.ToString()),
		entryTotalValue.Width(wProtein).Render(totals.protein.ToString()+" g"),
		entryTotalValue.Width(wCarbs).Render(totals.carbs.ToString()+" g"),
		entryTotalValue.Width(wFat).Render(totals.fat.ToString()+" g"),
	)
	rows = append(rows, totalRow)

	return lg.JoinVertical(lg.Left, rows...)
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
		{Key: "ctrl+d", Label: "delete"},
		{Key: "ctrl+e", Label: "edit"},
		{Key: "ctrl+f", Label: "foods"},
		{Key: "↑/↓", Label: "move"},
		{Key: "←→", Label: "date"},
	}
}

func (m dashboardModel) Cursor() *tea.Cursor { return nil }
