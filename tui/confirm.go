package tui

import (
	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
)

// Confirm is a generic yes/no modal. Set OnConfirm to the message that should
// propagate on `y`; `n` / `esc` just dismiss.
type Confirm struct {
	Prompt    string
	ItemName  string
	OnConfirm tea.Msg
}

func (m Confirm) Init() tea.Cmd { return nil }

func (m Confirm) Update(msg tea.Msg) (Modal, tea.Cmd) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}
	switch k.String() {
	case "y", "Y", "enter":
		confirmed := m.OnConfirm
		return m, tea.Batch(
			func() tea.Msg { return confirmed },
			DismissModal(),
		)
	case "n", "N", "esc", "q":
		return m, DismissModal()
	}
	return m, nil
}

func (m Confirm) View() string {
	hintLabel := formHintLabelStyle.Background(colorPanelBg)
	body := lg.JoinHorizontal(
		lg.Top,
		confirmWarnIcon.Render("! "),
		confirmPrompt.Render(m.Prompt),
		panelFillStyle.Render("   "),
		confirmItem.Render(m.ItemName),
		panelFillStyle.Render("  "),
		confirmQ.Render("?"),
	)
	hints := lg.JoinHorizontal(
		lg.Top,
		confirmYKey.Render(" y "),
		panelFillStyle.Render("  "),
		hintLabel.Render("yes"),
		panelFillStyle.Render("     "),
		confirmNKey.Render(" n "),
		panelFillStyle.Render("  "),
		hintLabel.Render("no / esc"),
	)
	w := max(lg.Width(body), lg.Width(hints))
	row := panelFillStyle.Width(w)
	return modalDangerStyle.Render(lg.JoinVertical(lg.Left,
		row.Render(body),
		row.Render(""),
		row.Render(hints),
	))
}

func (m Confirm) Keybindings() []KeyHint {
	return []KeyHint{
		{Key: "y", Label: "confirm", Primary: true},
		{Key: "n", Label: "cancel"},
		{Key: "esc", Label: "dismiss"},
	}
}
