package tui

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/rafael-takahashi/boba/db"
	"github.com/rafael-takahashi/boba/food"
	"github.com/rafael-takahashi/boba/units"
)

type foodModel struct {
	store        *db.Store
	allFoods     []food.Food
	visibleFoods []food.Food
	table        table.Model
	isSearching  bool
	searchQuery  string
	form         *foodFormModel
	loadErr      error
}

type foodsLoadedMsg struct {
	foods []food.Food
	err   error
}

func newFoodModel(store *db.Store) foodModel {
	cols := []table.Column{
		{Title: "Name", Width: 30},
		{Title: "Calories", Width: 20},
		{Title: "Protein", Width: 20},
		{Title: "Carbs", Width: 20},
		{Title: "Fat", Width: 20},
	}

	t := table.New(table.WithColumns(cols), table.WithFocused(true), table.WithHeight(15))
	t.SetStyles(foodTableStyles())

	return foodModel{store: store, table: t}
}

func foodTableStyles() table.Styles {
	s := table.DefaultStyles()
	s.Header = s.Header.
		Foreground(colorFgDim).
		Bold(true).
		BorderForeground(colorFgFaint)
	s.Selected = s.Selected.
		Foreground(colorCream).
		Background(colorSelBg).
		Bold(true)
	s.Cell = s.Cell.Foreground(colorFgDim)
	return s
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
	case tea.WindowSizeMsg:
		m.table.SetWidth(msg.Width)
		m.table.SetHeight(msg.Height - 6)
	case foodsLoadedMsg:
		m.allFoods = msg.foods
		m.loadErr = msg.err
		m.refresh()
	case foodDeleteRequestedMsg:
		// Backend-wired: call DeleteFood and reload.
		id := msg.id
		store := m.store
		return m, func() tea.Msg {
			if err := store.DeleteFood(context.Background(), id); err != nil {
				return errMsg{err: err}
			}
			rows, err := store.ListFoods(context.Background())
			return foodsLoadedMsg{foods: rows, err: err}
		}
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
		case "ctrl+a":
			form := newFoodForm(m.store, nil)
			m.form = &form
			return m, m.form.Init()
		case "ctrl+e":
			cursor := m.table.Cursor()
			if cursor < 0 || cursor >= len(m.visibleFoods) {
				return m, nil
			}
			selected := m.visibleFoods[cursor]
			form := newFoodForm(m.store, &selected)
			m.form = &form
			return m, m.form.Init()
		case "ctrl+d":
			cursor := m.table.Cursor()
			if cursor < 0 || cursor >= len(m.visibleFoods) {
				return m, nil
			}
			selected := m.visibleFoods[cursor]
			confirm := Confirm{
				Prompt:    "Delete food",
				ItemName:  selected.Name,
				OnConfirm: foodDeleteRequestedMsg{id: selected.ID, name: selected.Name},
			}
			return m, func() tea.Msg { return openModalMsg{modal: confirm} }
		case "/":
			m.isSearching = true
			return m, nil
		case "s":
			// TODO: sort cycling (name ↑/↓, kcal ↑/↓). Hint shown for design parity.
			return m, nil
		case "esc":
			return m, func() tea.Msg { return backToDashboardMsg{} }
		}
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m foodModel) View() string {
	if m.form != nil {
		return m.form.View()
	}
	if m.loadErr != nil {
		return fmt.Sprintf("error loading foods: %v", m.loadErr)
	}
	if len(m.allFoods) == 0 {
		return lg.JoinVertical(lg.Left,
			dashRowMuted.Render("No foods yet."),
			"",
			renderHints(m.Keybindings()),
		)
	}

	searchRow := m.renderSearchRow()

	return lg.JoinVertical(lg.Left,
		searchRow,
		m.table.View(),
	)
}

func (m foodModel) renderSearchRow() string {
	count := searchCountStyle.Render(fmt.Sprintf("· %d items", len(m.allFoods)))
	if m.isSearching || m.searchQuery != "" {
		count = searchCountStyle.Render(fmt.Sprintf("filtered · %d / %d", len(m.visibleFoods), len(m.allFoods)))
	}
	if !m.isSearching && m.searchQuery == "" {
		return lg.JoinHorizontal(lg.Top,
			searchLabelStyle.Render("Search:"), "  ",
			searchPromptStyle.Render("/"), " ",
			searchCountStyle.Render("(press / to filter)"),
			"   ",
			count,
		)
	}
	return lg.JoinHorizontal(lg.Top,
		searchLabelStyle.Render("Search:"), "  ",
		searchPromptStyle.Render("/"), " ",
		searchQueryStyle.Render(m.searchQuery),
		"   ",
		count,
	)
}

const searchPrefix = "Search:   / "

func (m foodModel) Cursor() *tea.Cursor {
	if m.form != nil {
		return m.form.Cursor()
	}
	if !m.isSearching {
		return nil
	}
	x := lg.Width(searchPrefix) + lg.Width(m.searchQuery)
	return tea.NewCursor(x, 0)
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
		{Key: "ctrl+a", Label: "add", Primary: true},
		{Key: "ctrl+e", Label: "edit"},
		{Key: "ctrl+d", Label: "delete"},
		{Key: "/", Label: "search"},
		{Key: "↑/↓", Label: "move"},
		{Key: "esc", Label: "back"},
	}
}

func (m foodModel) loadFoods() tea.Cmd {
	return func() tea.Msg {
		rows, err := m.store.ListFoods(context.Background())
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
	m.table.SetRows(toRows(filtered))
}

func toRows(foods []food.Food) []table.Row {
	cals := padWidth(foods, func(f food.Food) units.Tenths { return f.Calories })
	pro := padWidth(foods, func(f food.Food) units.Tenths { return f.Protein })
	car := padWidth(foods, func(f food.Food) units.Tenths { return f.Carbs })
	fat := padWidth(foods, func(f food.Food) units.Tenths { return f.Fat })

	rows := make([]table.Row, len(foods))
	for i, f := range foods {
		rows[i] = table.Row{
			f.Name,
			fmt.Sprintf("%*s %s", cals, f.Calories.ToString(), units.Kcal),
			fmt.Sprintf("%*s %s", pro, f.Protein.ToString(), units.Gram),
			fmt.Sprintf("%*s %s", car, f.Carbs.ToString(), units.Gram),
			fmt.Sprintf("%*s %s", fat, f.Fat.ToString(), units.Gram),
		}
	}
	return rows
}

func padWidth(foods []food.Food, pick func(food.Food) units.Tenths) int {
	w := 0
	for _, f := range foods {
		if n := len(pick(f).ToString()); n > w {
			w = n
		}
	}
	return w
}
