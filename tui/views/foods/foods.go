package foods

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/rafael-takahashi/boba/db"
	"github.com/rafael-takahashi/boba/tui/status"
)

type Model struct {
	store    *db.Store
	allFoods []db.Food
	loadErr  error
}

type foodsLoadedMsg struct {
	foods []db.Food
	err   error
}

func New(store *db.Store) Model {
	return Model{store: store}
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
	case foodsLoadedMsg:
		m.allFoods = msg.foods
		m.loadErr = msg.err
	}
	return m, nil
}

func (m Model) View() string {
	if m.loadErr != nil {
		return fmt.Sprintf("error loading foods: %v", m.loadErr)
	}
	if len(m.allFoods) == 0 {
		return "No foods yet."
	}
	var b strings.Builder
	for _, f := range m.allFoods {
		fmt.Fprintf(&b, "%-30s %s kcal  P %s  C %s  F %s\n",
			f.Name, f.Calories, f.Protein, f.Carbs, f.Fat)
	}
	return b.String()
}

func (m Model) Status() status.Status {
	return status.Status{Mode: "FOODS", Left: fmt.Sprintf("%d foods", len(m.allFoods))}
}