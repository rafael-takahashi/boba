package tui

import (
	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/rafael-takahashi/boba/config"
	"github.com/rafael-takahashi/boba/db"
)

type ViewID int

const (
	ViewDashboard ViewID = iota
	ViewFoods
	ViewImportOFF
)

type App struct {
	current       ViewID
	previous      ViewID // for esc-back from ImportOFF
	dashboard     dashboardModel
	foods         foodModel
	importOFF     importOFFModel
	modal         Modal
	width, height int
	store         *db.Store
	dbPath        string
	version       string
	targets       config.Targets
	lastErr       error
}

func NewApp(store *db.Store, dbPath, version string, targets config.Targets) App {
	return App{
		current:   ViewDashboard,
		dashboard: newDashboard(targets),
		foods:     newFoodModel(store),
		importOFF: newImportOFFModel(),
		store:     store,
		dbPath:    dbPath,
		version:   version,
		targets:   targets,
	}
}

func (a App) Init() tea.Cmd {
	return a.dashboard.Init()
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Resize: broadcast to every child so layouts stay current.
	if ws, ok := msg.(tea.WindowSizeMsg); ok {
		a.width, a.height = ws.Width, ws.Height
		a.dashboard, _ = a.dashboard.Update(ws)
		a.foods, _ = a.foods.Update(ws)
		a.importOFF, _ = a.importOFF.Update(ws)
		return a, nil
	}

	// Async error surface
	if e, ok := msg.(errMsg); ok {
		a.lastErr = e.err
		return a, nil
	}

	// Navigation / modal-control messages handled at root.
	switch m := msg.(type) {
	case backToDashboardMsg:
		a.current = ViewDashboard
		return a, nil
	case backToFoodsMsg:
		a.current = ViewFoods
		return a, nil
	case openImportRequestedMsg:
		a.previous = a.current
		a.current = ViewImportOFF
		return a, a.importOFF.Init()
	case openModalMsg:
		a.modal = m.modal
		return a, a.modal.Init()
	case dismissModalMsg:
		a.modal = nil
		return a, nil
	}

	// Active modal owns input.
	if a.modal != nil {
		var cmd tea.Cmd
		a.modal, cmd = a.modal.Update(msg)
		return a, cmd
	}

	// Global keys (no modal active).
	if k, ok := msg.(tea.KeyMsg); ok {
		// Any keypress clears a pending error banner.
		if a.lastErr != nil {
			a.lastErr = nil
		}
		switch k.String() {
		case "ctrl+c", "q":
			return a, tea.Quit
		case "?":
			a.modal = newHelpModal(a.helpTitle(), a.activeKeybindings())
			return a, a.modal.Init()
		case "ctrl+a":
			if a.current == ViewDashboard {
				a.modal = newQuickAddModal(a.store)
				return a, a.modal.Init()
			}
		case "ctrl+f":
			if a.current == ViewDashboard {
				a.current = ViewFoods
				return a, a.foods.Init()
			}
		}
	}

	// Route to active view.
	var cmd tea.Cmd
	switch a.current {
	case ViewDashboard:
		a.dashboard, cmd = a.dashboard.Update(msg)
	case ViewFoods:
		a.foods, cmd = a.foods.Update(msg)
	case ViewImportOFF:
		a.importOFF, cmd = a.importOFF.Update(msg)
	}
	return a, cmd
}

func (a App) View() tea.View {
	hints := "  " + renderHints(a.activeKeybindings())
	errLine := a.errorLine()

	belowH := 2 // blank line + hints
	if errLine != "" {
		belowH++
	}
	innerW := max(a.width-6, 1)
	innerH := max(a.height-belowH, 1)

	c := a.activeChrome()
	chromeRow := renderChromeRow(innerW, c)
	content := lg.JoinVertical(lg.Left, chromeRow, "", a.activeView())
	boxed := bodyBorderStyle.Width(max(a.width, 1)).Height(innerH).Render(content)

	parts := []string{boxed, "", hints}
	if errLine != "" {
		parts = append(parts, errLine)
	}
	full := lg.JoinVertical(lg.Left, parts...)

	var v tea.View
	if a.modal == nil {
		v = tea.NewView(full)
		v.Cursor = a.activeCursor()
	} else {
		overlay := a.modal.View()
		modalW, modalH := lg.Width(overlay), lg.Height(overlay)
		composed := lg.NewCompositor(
			lg.NewLayer(full).Z(0),
			lg.NewLayer(overlay).
				X((a.width-modalW)/2).
				Y((a.height-modalH)/2).
				Z(1),
		).Render()
		v = tea.NewView(composed)
	}
	v.AltScreen = true
	return v
}

func (a App) activeView() string {
	switch a.current {
	case ViewDashboard:
		return a.dashboard.View()
	case ViewFoods:
		return a.foods.View()
	case ViewImportOFF:
		return a.importOFF.View()
	}
	return ""
}

func (a App) activeChrome() Chrome {
	switch a.current {
	case ViewDashboard:
		return a.dashboard.Chrome()
	case ViewFoods:
		return a.foods.Chrome()
	case ViewImportOFF:
		return a.importOFF.Chrome()
	}
	return defaultChrome()
}

func (a App) activeCursor() *tea.Cursor {
	switch a.current {
	case ViewFoods:
		return a.foods.Cursor()
	case ViewDashboard:
		return a.dashboard.Cursor()
	case ViewImportOFF:
		return a.importOFF.Cursor()
	}
	return nil
}

func (a App) activeKeybindings() []KeyHint {
	if a.modal != nil {
		if kb, ok := a.modal.(Keybinder); ok {
			return kb.Keybindings()
		}
	}
	switch a.current {
	case ViewDashboard:
		return a.dashboard.Keybindings()
	case ViewFoods:
		return a.foods.Keybindings()
	case ViewImportOFF:
		return a.importOFF.Keybindings()
	}
	return nil
}

func (a App) helpTitle() string {
	switch a.current {
	case ViewDashboard:
		return "Dashboard"
	case ViewFoods:
		return "Foods"
	case ViewImportOFF:
		return "Import"
	}
	return "Help"
}
