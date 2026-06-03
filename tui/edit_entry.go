package tui

import (
	"context"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/rafael-takahashi/boba/units"
)

type entryUpdater interface {
	UpdateEntry(ctx context.Context, id int64, grams units.Tenths) error
}

// editGramsModal is the "edit entry" overlay (ctrl+e from the dashboard). It
// edits only the grams of the entry under the cursor; on save it persists the
// new grams via UpdateEntry, and App reloads the dashboard. The food itself
// isn't editable — add and delete are cheap enough that swapping a food is
// delete + re-add.
type editGramsModal struct {
	store   entryUpdater
	id      int64
	food    string
	grams   string
	saveErr error
}

func newEditGramsModal(
	store entryUpdater, id int64, food string, grams units.Tenths,
) editGramsModal {
	return editGramsModal{
		store: store,
		id:    id,
		food:  food,
		grams: grams.ToString(),
	}
}

func (m editGramsModal) updateCmd(grams units.Tenths) tea.Cmd {
	store := m.store
	id := m.id
	return func() tea.Msg {
		return entrySavedMsg{err: store.UpdateEntry(context.Background(), id, grams)}
	}
}

func (m editGramsModal) Init() tea.Cmd { return nil }

func (m editGramsModal) Update(msg tea.Msg) (Modal, tea.Cmd) {
	switch msg := msg.(type) {
	case entrySavedMsg:
		m.saveErr = msg.err
		return m, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			return m, DismissModal()
		case "enter":
			// Refuse empty or zero — there's nothing to save, and a zero entry
			// is meaningless. Same rule as the add modal grams.
			g, err := units.ParseTenths(m.grams)
			if err != nil || g <= 0 {
				return m, nil
			}
			return m, m.updateCmd(g)
		case "backspace":
			if len(m.grams) > 0 {
				m.grams = m.grams[:len(m.grams)-1]
			}
		default:
			s := msg.String()
			if utf8.RuneCountInString(s) != 1 || len(m.grams) >= pickGramsMax {
				return m, nil
			}
			// Tentatively append and keep only if it stays a valid non-negative
			// number with at most one decimal — same rule as the add modal grams.
			if candidate := m.grams + s; validateNumeric(candidate) == nil {
				m.grams = candidate
			}
		}
	}
	return m, nil
}

func (m editGramsModal) View() string {
	subtitle := lg.JoinHorizontal(lg.Top,
		addSelLabel.Render("editing"),
		addDot.Render("  ·  "),
		addSelValName.Render(ansi.Truncate(m.food, modalNameMax, "…")),
	)
	grams := lg.JoinHorizontal(lg.Top,
		addGramsLabel.Render("Enter grams "),
		addSearchPrompt.Render("› "),
		addGramsValue.Render(m.grams),
		addCaret.Render(" "),
	)
	lines := []string{addTitle.Render("Edit entry"), "", subtitle, "", grams}
	if m.saveErr != nil {
		lines = append(lines, "", addErrStyle.Render("update failed: "+m.saveErr.Error()))
	}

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

func (m editGramsModal) Keybindings() []KeyHint {
	return []KeyHint{
		{Key: "⏎", Label: "save"},
		{Key: "esc", Label: "cancel"},
	}
}
