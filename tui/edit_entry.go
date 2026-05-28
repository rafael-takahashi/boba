package tui

import (
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/rafael-takahashi/boba/units"
)

// editGramsModal is the "edit entry" overlay (ctrl+e from the dashboard). It
// edits only the grams of the entry under the cursor; on save the dashboard
// rescales that entry's totals proportionally. The food itself isn't editable —
// add and delete are cheap enough that swapping a food is delete + re-add.
type editGramsModal struct {
	index    int          // which dashboard entry this edits
	food     string       // display label for the entry being edited
	oldGrams units.Tenths // current grams, shown pre-filled
	grams    string       // the in-progress input
}

func newEditGramsModal(index int, food string, grams units.Tenths) editGramsModal {
	return editGramsModal{
		index:    index,
		food:     food,
		oldGrams: grams,
		grams:    grams.ToString(),
	}
}

// entryGramsEditedMsg is emitted on save with the new grams value. The dashboard
// rescales the entry at the given index.
type entryGramsEditedMsg struct {
	index int
	grams units.Tenths
}

func (m editGramsModal) Init() tea.Cmd { return nil }

func (m editGramsModal) Update(msg tea.Msg) (Modal, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch k.String() {
	case "esc":
		return m, DismissModal()
	case "enter":
		// Refuse empty or zero — there's nothing to save, and a zero would
		// become an un-rescalable divisor for any future edit.
		g, err := units.ParseTenths(m.grams)
		if err != nil || g <= 0 {
			return m, nil
		}
		edited := entryGramsEditedMsg{index: m.index, grams: g}
		return m, tea.Batch(func() tea.Msg { return edited }, DismissModal())
	case "backspace":
		if len(m.grams) > 0 {
			m.grams = m.grams[:len(m.grams)-1]
		}
	default:
		s := k.String()
		if utf8.RuneCountInString(s) != 1 || len(m.grams) >= pickGramsMax {
			return m, nil
		}
		// Tentatively append and keep only if it stays a valid non-negative
		// number with at most one decimal — same rule as the add modal grams.
		if candidate := m.grams + s; validateNumeric(candidate) == nil {
			m.grams = candidate
		}
	}
	return m, nil
}

func (m editGramsModal) View() string {
	context := lg.JoinHorizontal(lg.Top,
		addSelLabel.Render("editing"),
		addDot.Render("  ·  "),
		addSelValName.Render(m.food),
	)
	grams := lg.JoinHorizontal(lg.Top,
		addGramsLabel.Render("Enter grams "),
		addSearchPrompt.Render("› "),
		addGramsValue.Render(m.grams),
		addCaret.Render(" "),
	)
	lines := []string{addTitle.Render("edit entry"), "", context, "", grams, "", m.hints()}

	maxW := 0
	for _, l := range lines {
		if w := lg.Width(l); w > maxW {
			maxW = w
		}
	}
	for i, l := range lines {
		lines[i] = addPanelFill.Width(maxW).Render(l)
	}
	return modalPanelStyle.Render(lg.JoinVertical(lg.Left, lines...))
}

func (m editGramsModal) hints() string {
	gap := addPanelFill.Render("   ")
	pill := func(key, label string, primary bool) string {
		chip := addKeyNeutral
		if primary {
			chip = addKeyPrimary
		}
		return chip.Render(" "+key+" ") + addHintLabel.Render(" "+label)
	}
	return lg.JoinHorizontal(lg.Top,
		pill("⏎", "save", true), gap,
		pill("esc", "cancel", false),
	)
}

func (m editGramsModal) Keybindings() []KeyHint {
	return []KeyHint{
		{Key: "⏎", Label: "save", Primary: true},
		{Key: "esc", Label: "cancel"},
	}
}
