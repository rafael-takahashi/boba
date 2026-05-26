package foods

import (
	"context"
	"fmt"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"github.com/rafael-takahashi/boba/db"
	"github.com/rafael-takahashi/boba/tui/status"
	"github.com/rafael-takahashi/boba/units"
)

type Model struct {
	store    *db.Store
	allFoods []db.Food
	table    table.Model
	loadErr  error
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
		m.table.SetHeight(msg.Height - 1)
	case foodsLoadedMsg:
		m.allFoods = msg.foods
		m.loadErr = msg.err
		rows := make([]table.Row, len(m.allFoods))
		for i, f := range m.allFoods {
			rows[i] = table.Row{
				f.Name,
				f.Calories.String(units.Kcal),
				f.Protein.String(units.Gram),
				f.Carbs.String(units.Gram),
				f.Fat.String(units.Gram),
			}
		}
		m.table.SetRows(rows)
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
	return m.table.View()
}

func (m Model) Status() status.Status {
	return status.Status{Mode: "FOODS", Left: fmt.Sprintf("%d foods", len(m.allFoods))}
}
