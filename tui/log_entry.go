package tui

import (
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/rafael-takahashi/boba/db"
	"github.com/rafael-takahashi/boba/food"
)

// quickAddModal: fuzzy-search a food from the local DB. Step 1 of the
// quick-add flow. Step 2 (grams entry) is intentionally left for follow-up;
// `enter` emits foodPickedMsg and dismisses.
type quickAddModal struct {
	store    *db.Store
	input    textinput.Model
	all      []food.Food
	filtered []food.Food
	cursor   int
	loadErr  error
}

type quickAddFoodsLoadedMsg struct {
	foods []food.Food
	err   error
}

func newQuickAddModal(store *db.Store) quickAddModal {
	ti := textinput.New()
	ti.Placeholder = "rice"
	ti.Prompt = ""
	ti.SetWidth(40)
	return quickAddModal{store: store, input: ti}
}

func (m quickAddModal) Init() tea.Cmd {
	return tea.Batch(
		m.input.Focus(),
		m.loadFoods(),
	)
}

func (m quickAddModal) loadFoods() tea.Cmd {
	store := m.store
	return func() tea.Msg {
		rows, err := store.ListFoods(context.Background())
		return quickAddFoodsLoadedMsg{foods: rows, err: err}
	}
}

func (m quickAddModal) Update(msg tea.Msg) (Modal, tea.Cmd) {
	switch msg := msg.(type) {
	case quickAddFoodsLoadedMsg:
		m.all = msg.foods
		m.loadErr = msg.err
		m.refilter()
		return m, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			return m, DismissModal()
		case "enter":
			if len(m.filtered) == 0 {
				return m, nil
			}
			picked := m.filtered[m.cursor]
			return m, tea.Batch(
				func() tea.Msg { return foodPickedMsg{food: picked} },
				DismissModal(),
			)
		case "up", "k", "ctrl+k":
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil
		case "down", "j", "ctrl+j":
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
			}
			return m, nil
		}
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		m.refilter()
		return m, cmd
	}
	return m, nil
}

func (m *quickAddModal) refilter() {
	q := strings.ToLower(strings.TrimSpace(m.input.Value()))
	if q == "" {
		m.filtered = m.all
	} else {
		out := make([]food.Food, 0, len(m.all))
		for _, f := range m.all {
			if strings.Contains(strings.ToLower(f.Name), q) {
				out = append(out, f)
			}
		}
		m.filtered = out
	}
	if m.cursor >= len(m.filtered) {
		m.cursor = 0
	}
}

func (m quickAddModal) View() string {
	sep := formBreadcrumbSep.Render(" › ")
	crumbs := formBreadcrumbDim.Render("add entry") + sep +
		formBreadcrumbDim.Render("food") + sep +
		formBreadcrumbActive.Render(m.input.View())

	var box string
	if m.loadErr != nil {
		box = quickMatchBox.Render(formErrorStyle.Render("error: " + m.loadErr.Error()))
	} else if len(m.filtered) == 0 {
		box = quickMatchBox.Render(quickRowMuted.Render("No matches."))
	} else {
		header := offSubText.Render(fmt.Sprintf("%d matches", len(m.filtered)))
		rows := make([]string, 0, len(m.filtered)+1)
		rows = append(rows, header)
		visible := m.filtered
		if len(visible) > 5 {
			visible = visible[:5]
		}
		for i, f := range visible {
			cursor := "  "
			name := quickRow.Render(f.Name)
			kcal := quickRowMuted.Render(fmt.Sprintf("%s kcal", f.Calories.ToString()))
			if i == m.cursor {
				cursor = dashCursorStyle.Render("▸ ")
				name = quickSelRow.Render(f.Name)
				kcal = quickRowKcal.Render(fmt.Sprintf("%s kcal", f.Calories.ToString()))
			}
			rows = append(rows, cursor+name+"   "+kcal)
		}
		box = quickMatchBox.Render(lg.JoinVertical(lg.Left, rows...))
	}

	var selected string
	if len(m.filtered) > 0 && m.cursor < len(m.filtered) {
		f := m.filtered[m.cursor]
		selected = quickRowMuted.Render("selected: ") +
			quickSelRow.Render(f.Name) +
			quickRowMuted.Render(fmt.Sprintf("  ·  %s kcal/100g  ·  %sp / %sc / %sf",
				f.Calories.ToString(), f.Protein.ToString(), f.Carbs.ToString(), f.Fat.ToString()))
	}

	parts := []string{crumbs, "", box}
	if selected != "" {
		parts = append(parts, "", selected)
	}
	return modalPanelStyle.Render(lg.JoinVertical(lg.Left, parts...))
}

func (m quickAddModal) Keybindings() []KeyHint {
	return []KeyHint{
		{Key: "↑↓", Label: "select"},
		{Key: "⏎", Label: "pick", Primary: true},
		{Key: "tab", Label: "grams (TODO)"},
		{Key: "esc", Label: "cancel"},
	}
}

