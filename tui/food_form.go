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
	"github.com/rafael-takahashi/boba/db"
	"github.com/rafael-takahashi/boba/food"
	"github.com/rafael-takahashi/boba/units"
)

type dismissFormMsg struct{}

type foodSavedMsg struct {
	food food.Food
	err  error
}

type foodFormModel struct {
	inputs   []textinput.Model
	focused  int
	original *food.Food
	saveErr  error
	store    *db.Store
}

const (
	fName = iota
	fCalories
	fProtein
	fCarbs
	fFat
)

func newFoodForm(store *db.Store, original *food.Food) foodFormModel {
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

	if original != nil {
		inputs[fName].SetValue(original.Name)
		inputs[fCalories].SetValue(original.Calories.ToString())
		inputs[fProtein].SetValue(original.Protein.ToString())
		inputs[fCarbs].SetValue(original.Carbs.ToString())
		inputs[fFat].SetValue(original.Fat.ToString())
	}

	return foodFormModel{inputs: inputs, original: original, store: store}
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
	var title string
	if m.original == nil {
		title = formTitleStyle.Render("New food") + formSubtitleStyle.Render(" · macros per 100g")
	} else {
		title = formTitleStyle.Render("Edit food") + formSubtitleStyle.Render(" · "+m.original.Name)
	}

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
		return lg.JoinHorizontal(lg.Top, formLabelStyle.Render(label), box.Render(m.inputs[idx].View()))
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

	saveStyle := formHintActiveStyle
	if !m.isValid() {
		saveStyle = formHintDisabledStyle
	}
	hint := strings.Join([]string{
		formHintKeyStyle.Render("[tab]") + " " + formHintLabelStyle.Render("next"),
		formHintKeyStyle.Render("[shift-tab]") + " " + formHintLabelStyle.Render("prev"),
		saveStyle.Render("[⏎]") + " " + saveStyle.Render("save"),
		formHintKeyStyle.Render("[esc]") + " " + formHintLabelStyle.Render("cancel"),
	}, "   ")

	parts := []string{
		title,
		"",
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
		parts = append(parts, "", formErrorStyle.Render(fmt.Sprintf("save failed: %s", m.saveErr.Error())))
	}
	parts = append(parts, "", hint)

	return lg.JoinVertical(lg.Left, parts...)
}

func (m foodFormModel) Cursor() *tea.Cursor {
	return nil
}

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

func (m foodFormModel) saveCmd() tea.Cmd {
	f := toFood(m.inputs)
	store := m.store
	original := m.original
	return func() tea.Msg {
		ctx := context.Background()
		if original == nil {
			saved, err := store.InsertFood(ctx, f)
			return foodSavedMsg{food: saved, err: err}
		}
		err := store.UpdateFood(ctx, original.ID, f)
		f.ID = original.ID
		return foodSavedMsg{food: f, err: err}
	}
}

func toFood(formFields []textinput.Model) food.Food {
	cal, _ := units.ParseTenths(formFields[fCalories].Value())
	pro, _ := units.ParseTenths(formFields[fProtein].Value())
	car, _ := units.ParseTenths(formFields[fCarbs].Value())
	fat, _ := units.ParseTenths(formFields[fFat].Value())
	return food.Food{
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

func (m *foodFormModel) cycleFocus(dir int) tea.Cmd {
	m.inputs[m.focused].Blur()
	m.focused = (m.focused + dir + len(m.inputs)) % len(m.inputs)
	return m.inputs[m.focused].Focus()
}

func dismissFormCmd() tea.Msg { return dismissFormMsg{} }
