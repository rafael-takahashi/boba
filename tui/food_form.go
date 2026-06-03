package tui

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/rafael-takahashi/boba/domain"
	"github.com/rafael-takahashi/boba/units"
)

type foodWriter interface {
	InsertFood(ctx context.Context, f domain.Food) error
	UpdateFood(ctx context.Context, id int64, f domain.Food) error
}

type foodSavedMsg struct {
	err error
}

type foodFormModel struct {
	inputs   []textinput.Model
	focused  int
	original *domain.Food
	saveErr  error
	store    foodWriter
}

const (
	fName = iota
	fCalories
	fProtein
	fCarbs
	fFat
)

const (
	foodCalMax   = 5
	foodMacroMax = 5
)

func newFoodForm(store foodWriter, original, seed *domain.Food) foodFormModel {
	mk := func(placeholder string, validate textinput.ValidateFunc) textinput.Model {
		ti := textinput.New()
		ti.Placeholder = placeholder
		ti.Validate = validate
		ti.Prompt = "  "
		return ti
	}

	inputs := []textinput.Model{
		mk("name", nil),
		mk("0.0", validateNumeric),
		mk("0.0", validateNumeric),
		mk("0.0", validateNumeric),
		mk("0.0", validateNumeric),
	}
	inputs[fName].SetWidth(60)
	inputs[fCalories].SetWidth(10)
	inputs[fProtein].SetWidth(6)
	inputs[fCarbs].SetWidth(6)
	inputs[fFat].SetWidth(6)
	// No CharLimit on the name: users (and long FDC names) are never capped on
	// input. Length is a display concern, handled with ellipsis at each render
	// site, not a storage one.
	inputs[fCalories].CharLimit = foodCalMax
	inputs[fProtein].CharLimit = foodMacroMax
	inputs[fCarbs].CharLimit = foodMacroMax
	inputs[fFat].CharLimit = foodMacroMax

	// original (edit) and seed (import) both prefill the fields; only original
	// also makes the save an update. They are mutually exclusive.
	if prefill := original; prefill != nil || seed != nil {
		if prefill == nil {
			prefill = seed
		}
		inputs[fName].SetValue(prefill.Name)
		inputs[fCalories].SetValue(prefill.Calories.ToString())
		inputs[fProtein].SetValue(prefill.Protein.ToString())
		inputs[fCarbs].SetValue(prefill.Carbs.ToString())
		inputs[fFat].SetValue(prefill.Fat.ToString())
	}

	return foodFormModel{inputs: inputs, original: original, store: store}
}

func (m foodFormModel) saveCmd() tea.Cmd {
	f := toFood(m.inputs)
	store := m.store
	original := m.original
	return func() tea.Msg {
		ctx := context.Background()
		if original == nil {
			return foodSavedMsg{err: store.InsertFood(ctx, f)}
		}
		return foodSavedMsg{err: store.UpdateFood(ctx, original.ID, f)}
	}
}

func (m foodFormModel) Init() tea.Cmd {
	return m.inputs[m.focused].Focus()
}

func (m foodFormModel) Update(msg tea.Msg) (foodFormModel, tea.Cmd) {
	switch msg := msg.(type) {
	case foodSavedMsg:
		m.saveErr = msg.err
		return m, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "tab":
			cmd := m.cycleFocus(+1)
			return m, cmd
		case "shift+tab":
			cmd := m.cycleFocus(-1)
			return m, cmd
		case "esc":
			return m, dismissFormCmd
		case "ctrl+q":
			return m, func() tea.Msg { return openImportRequestedMsg{} }
		case "enter":
			if m.isValid() {
				return m, m.saveCmd()
			}
			return m, nil
		}

		var cmd tea.Cmd
		if m.focused == fName {
			m.inputs[m.focused], cmd = m.inputs[m.focused].Update(msg)
		} else {
			prev := m.inputs[m.focused].Value()
			prevPos := m.inputs[m.focused].Position()
			m.inputs[m.focused], cmd = m.inputs[m.focused].Update(msg)
			if m.inputs[m.focused].Err != nil {
				m.inputs[m.focused].SetValue(prev)
				m.inputs[m.focused].SetCursor(prevPos)
				m.inputs[m.focused].Err = nil
			}
		}
		return m, cmd
	}

	return m, nil
}

func (m foodFormModel) View() string {
	sep := formBreadcrumbSep.Render(" › ")
	var crumbs string
	if m.original == nil {
		crumbs = formBreadcrumbDim.Render("foods") + sep + formBreadcrumbActive.Render("new")
	} else {
		crumbs = formBreadcrumbDim.Render("foods") + sep +
			formBreadcrumbDim.Render(m.original.Name) + sep +
			formBreadcrumbActive.Render("edit")
	}

	row := func(label string, idx int) string {
		box := formBorderBlurred
		if idx == m.focused {
			box = formBorderFocused
		}
		return lg.JoinHorizontal(
			lg.Top, formLabelStyle.Render(label), box.Render(m.inputs[idx].View()))
	}

	name := row("name", fName)
	cal := row("kcal/100g", fCalories)
	macros := lg.JoinHorizontal(
		lg.Top,
		row("protein", fProtein), "  ",
		row("carbs", fCarbs), "  ",
		row("fat", fFat),
	)

	decimalHint := formStaticHintStyle.Render("numerics · up to 1 decimal place")

	parts := []string{
		crumbs,
		"",
		name,
		"",
		cal,
		"",
		macros,
		"",
		decimalHint,
	}
	if m.saveErr != nil {
		parts = append(parts, "",
			formErrorStyle.Render(fmt.Sprintf("save failed: %s", m.saveErr.Error())))
	}

	return lg.JoinVertical(lg.Left, parts...)
}

func (m foodFormModel) Chrome() Chrome {
	if m.original == nil {
		left := chromeTitleStyle.Render("New food") +
			chromeBorderStyle.Render(" · ") +
			chromeSubtitleStyle.Render("macros per 100g")
		right := chromeRightStyle.Render("esc to cancel")
		return Chrome{Left: left, Right: right}
	}
	left := chromeTitleStyle.Render("Edit food") +
		chromeBorderStyle.Render(" · ") +
		chromeSubtitleStyle.Render(m.original.Name)
	right := chromeRightStyle.Render(fmt.Sprintf("id #%d", m.original.ID))
	return Chrome{Left: left, Right: right}
}

func (m foodFormModel) Cursor() *tea.Cursor {
	return nil
}

func (m foodFormModel) Keybindings() []KeyHint {
	return []KeyHint{
		{Key: "tab", Label: "next field"},
		{Key: "shift-tab", Label: "prev field"},
		{Key: "⏎", Label: "save"},
		{Key: "ctrl+q", Label: "import from food data central"},
		{Key: "esc", Label: "cancel"},
	}
}

// --- helpers ---

func (m foodFormModel) isValid() bool {
	if strings.TrimSpace(m.inputs[fName].Value()) == "" {
		return false
	}
	for _, i := range []int{fCalories, fProtein, fCarbs, fFat} {
		v := m.inputs[i].Value()
		if v == "" {
			return false
		}
		if _, err := units.ParseTenths(v); err != nil {
			return false
		}
	}
	return true
}

func (m *foodFormModel) cycleFocus(dir int) tea.Cmd {
	m.inputs[m.focused].Blur()
	m.focused = (m.focused + dir + len(m.inputs)) % len(m.inputs)
	return m.inputs[m.focused].Focus()
}

func toFood(formFields []textinput.Model) domain.Food {
	cal, _ := units.ParseTenths(formFields[fCalories].Value())
	pro, _ := units.ParseTenths(formFields[fProtein].Value())
	car, _ := units.ParseTenths(formFields[fCarbs].Value())
	fat, _ := units.ParseTenths(formFields[fFat].Value())
	return domain.Food{
		Name:     strings.TrimSpace(formFields[fName].Value()),
		Calories: cal,
		Protein:  pro,
		Carbs:    car,
		Fat:      fat,
	}
}

var numericPattern = regexp.MustCompile(`^\d*(\.\d?)?$`)

func validateNumeric(s string) error {
	if !numericPattern.MatchString(s) {
		return errors.New("not numeric")
	}
	return nil
}

func dismissFormCmd() tea.Msg { return dismissFormMsg{} }
