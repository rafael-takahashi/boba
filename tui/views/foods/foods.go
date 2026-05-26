package foods

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/rafael-takahashi/boba/db"
	"github.com/rafael-takahashi/boba/tui/msgs"
	"github.com/rafael-takahashi/boba/tui/status"
	"github.com/rafael-takahashi/boba/units"
)

type Model struct {
	store       *db.Store
	allFoods    []db.Food
	table       table.Model
	isSearching bool
	searchQuery string
	loadErr     error
}

type foodsLoadedMsg struct {
	foods []db.Food
	err   error
}

func New(store *db.Store) Model {
	cols := []table.Column{
		{Title: "Name", Width: 30},
		{Title: "Calories", Width: 20},
		{Title: "Protein", Width: 20},
		{Title: "Carbs", Width: 20},
		{Title: "Fat", Width: 20},
	}

	t := table.New(table.WithColumns(cols), table.WithFocused(true), table.WithHeight(15))

	return Model{store: store, table: t}
}

func (m Model) loadFoods() tea.Cmd {
	return func() tea.Msg {
		rows, err := m.store.ListFoods(context.Background())
		return foodsLoadedMsg{foods: rows, err: err}
	}
}

func (m Model) Init() tea.Cmd {
	return m.loadFoods()
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.table.SetWidth(msg.Width)
		m.table.SetHeight(msg.Height - 2)
	case foodsLoadedMsg:
		m.allFoods = msg.foods
		m.loadErr = msg.err
		m.refresh()
	case tea.KeyMsg:
		if m.isSearching {
			switch msg.String() {
			case "esc", "enter":
				m.isSearching = false
			case "backspace":
				if len(m.searchQuery) > 0 {
					m.searchQuery = m.searchQuery[:len(m.searchQuery)-1]
					m.refresh()
				}
			default:
				s := msg.String()
				if utf8.RuneCountInString(s) == 1 {
					m.searchQuery += s
				} else if s == "space" {
					m.searchQuery += " "
				} else {
					return m, nil
				}
				m.refresh()
			}
			return m, nil
		}
		switch msg.String() {
		case "a":
			// ADD
		case "e":
			// EDIT
		case "d":
			// DELETE
		case "/":
			m.isSearching = true
			return m, nil
		case "esc":
			return m, func() tea.Msg { return msgs.BackToDashboardMsg{} }
		}
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m Model) View() string {
	if m.loadErr != nil {
		return fmt.Sprintf("error loading foods: %v", m.loadErr)
	}
	if len(m.allFoods) == 0 {
		return "No foods yet."
	}
	searchRow := ""
	if m.isSearching {
		searchRow =
			searchLabelStyle.Render("Search:") + " " +
				searchPromptStyle.Render("/") + " " +
				searchQueryStyle.Render(m.searchQuery)
	}
	return lg.JoinVertical(lg.Left, searchRow, m.table.View())
}

const searchPrefix = "Search: / "

func (m Model) Cursor() *tea.Cursor {
	if !m.isSearching {
		return nil
	}
	x := lg.Width(searchPrefix) + lg.Width(m.searchQuery)
	return tea.NewCursor(x, 0)
}

func (m Model) Status() status.Status {
	return status.Status{Mode: "FOODS", Left: fmt.Sprintf("%d foods", len(m.allFoods))}
}

func (m *Model) refresh() {
	var filtered []db.Food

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

	m.table.SetRows(toRows(filtered))
}

func toRows(foods []db.Food) []table.Row {
	rows := make([]table.Row, len(foods))

	for i, f := range foods {
		rows[i] = table.Row{
			f.Name,
			f.Calories.String(units.Kcal),
			f.Protein.String(units.Gram),
			f.Carbs.String(units.Gram),
			f.Fat.String(units.Gram),
		}
	}

	return rows
}
