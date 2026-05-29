package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
)

type KeyHint struct {
	Key     string
	Label   string
	Primary bool
}

type Keybinder interface {
	Keybindings() []KeyHint
}

type helpModal struct {
	title string
	hints []KeyHint
}

func newHelpModal(title string, hints []KeyHint) helpModal {
	return helpModal{title: title, hints: hints}
}

func (m helpModal) Init() tea.Cmd { return nil }

func (m helpModal) Update(msg tea.Msg) (Modal, tea.Cmd) {
	if _, ok := msg.(tea.KeyPressMsg); ok {
		return m, DismissModal()
	}
	return m, nil
}

func (m helpModal) View() string {
	rows := make([]string, 0, len(m.hints)+2)
	rows = append(rows, helpTitleStyle.Render(m.title), "")
	keyW := 0
	for _, h := range m.hints {
		if n := lg.Width("[" + h.Key + "]"); n > keyW {
			keyW = n
		}
	}
	for _, h := range m.hints {
		keyText := "[" + h.Key + "]"
		key := helpKeyStyle.Render(keyText) + strings.Repeat(" ", keyW-lg.Width(keyText)+2)
		rows = append(rows, key+helpLabelStyle.Render(h.Label))
	}
	rows = append(rows, "", helpLabelStyle.Render("press any key to dismiss"))
	return modalPanelStyle.Render(lg.JoinVertical(lg.Left, rows...))
}

func renderHints(hints []KeyHint) string {
	parts := make([]string, 0, len(hints))
	for _, h := range hints {
		chip := hintNeutralKey
		if h.Primary {
			chip = hintPrimaryKey
		}
		parts = append(parts, chip.Render(h.Key)+hintLabelDim.Render(" "+h.Label))
	}
	sep := hintLabelDim.Render("  ")
	return strings.Join(parts, sep)
}
