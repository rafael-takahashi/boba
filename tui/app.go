package tui

import (
	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/rafael-takahashi/boba/api"
	"github.com/rafael-takahashi/boba/config"
	"github.com/rafael-takahashi/boba/db"
)

type ViewID int

const (
	ViewDashboard ViewID = iota
	ViewFoods
	ViewFoodForm
	ViewImport
)

// Layout constants shared by app.View and the child-view content-size math.
// belowH = blank + hints row beneath the bordered box.
// borderH = top + bottom border of the body box.
// chromeH = chrome row + blank row drawn inside the box, above the active view.
const (
	belowH  = 2
	borderH = 2
	chromeH = 2
	// sideInsetW = the body box's horizontal inset: Padding(0, 2) on each side
	// (4) plus the 2 border columns. Subtract from the terminal width to get the
	// usable inner content width.
	sideInsetW = 6

	// Screen-space origin of the active view's content (top-left cell of the
	// view, after the box border, padding, chrome row and blank row). Views that
	// place a real terminal cursor — e.g. the foods search — derive from these so
	// the cursor follows the layout instead of hardcoding it.
	contentOriginX = sideInsetW / 2      // left border (1) + left padding (2)
	contentOriginY = borderH/2 + chromeH // top border (1) + chrome row + blank row
)

type App struct {
	current       ViewID
	previous      ViewID // for esc-back from Import
	dashboard     dashboardModel
	foods         foodModel
	foodForm      *foodFormModel
	importView    importModel
	modal         Modal
	width, height int
	store         *db.Store
	dbPath        string
	version       string
	targets       config.Targets
}

func NewApp(store *db.Store, dbPath, version string, targets config.Targets, source api.FoodSource) App {
	return App{
		current:    ViewDashboard,
		dashboard:  newDashboard(store, targets),
		foods:      newFoodModel(store),
		importView: newImportModel(source),
		store:      store,
		dbPath:     dbPath,
		version:    version,
		targets:    targets,
	}
}

func (a App) Init() tea.Cmd {
	return a.dashboard.Init()
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if ws, ok := msg.(tea.WindowSizeMsg); ok {
		a.width, a.height = ws.Width, ws.Height
		a.dashboard, _ = a.dashboard.Update(ws)
		a.foods, _ = a.foods.Update(ws)
		a.importView, _ = a.importView.Update(ws)

		cs := contentSizeMsg{
			width:  max(a.width-sideInsetW, 1),
			height: max(a.height-belowH-borderH-chromeH, 1),
		}
		a.dashboard, _ = a.dashboard.Update(cs)
		a.foods, _ = a.foods.Update(cs)
		a.importView, _ = a.importView.Update(cs)
		return a, nil
	}

	switch m := msg.(type) {
	case backToDashboardMsg:
		a.current = ViewDashboard
		return a, nil
	case backFromImportMsg:
		a.current = a.previous
		return a, nil
	case openFoodFormMsg:
		form := newFoodForm(a.store, m.original, m.seed)
		a.foodForm = &form
		a.current = ViewFoodForm
		return a, form.Init()
	case dismissFormMsg:
		a.current = ViewFoods
		a.foodForm = nil
		return a, nil
	case foodSavedMsg:
		if m.err == nil {
			a.current = ViewFoods
			a.foodForm = nil
			return a, a.foods.loadFoods()
		}
		if a.foodForm != nil {
			f, cmd := a.foodForm.Update(m)
			a.foodForm = &f
			return a, cmd
		}
		return a, nil
	case entrySavedMsg:
		if m.err == nil {
			a.modal = nil
			return a, a.dashboard.loadEntries()
		}
		if a.modal != nil {
			a.modal, _ = a.modal.Update(m)
		}
		return a, nil
	case openImportRequestedMsg:
		a.previous = a.current
		a.importView.reset()
		a.current = ViewImport
		return a, a.importView.Init()
	case openModalMsg:
		a.modal = m.modal
		return a, a.modal.Init()
	case dismissModalMsg:
		a.modal = nil
		return a, nil
	}

	if a.modal != nil {
		var cmd tea.Cmd
		a.modal, cmd = a.modal.Update(msg)
		return a, cmd
	}

	if k, ok := msg.(tea.KeyPressMsg); ok {
		switch k.String() {
		case "ctrl+c", "q":
			return a, tea.Quit
		case "?":
			a.modal = newHelpModal(a.helpTitle(), a.activeKeybindings())
			return a, a.modal.Init()
		case "a":
			if a.current == ViewDashboard {
				a.modal = newAddEntryModal(a.store)
				return a, a.modal.Init()
			}
		case "f":
			if a.current == ViewDashboard {
				a.current = ViewFoods
				return a, a.foods.Init()
			}
		}
	}

	var cmd tea.Cmd
	switch a.current {
	case ViewDashboard:
		a.dashboard, cmd = a.dashboard.Update(msg)
	case ViewFoods:
		a.foods, cmd = a.foods.Update(msg)
	case ViewFoodForm:
		if a.foodForm != nil {
			var f foodFormModel
			f, cmd = a.foodForm.Update(msg)
			a.foodForm = &f
		}
	case ViewImport:
		a.importView, cmd = a.importView.Update(msg)
	}
	return a, cmd
}

func (a App) View() tea.View {
	hints := "  " + renderHints(a.activeKeybindings())

	innerW := max(a.width-sideInsetW, 1)
	innerH := max(a.height-belowH-borderH, 1)

	c := a.activeChrome()
	chromeRow := renderChromeRow(innerW, c)
	// Pad content to exactly innerH rows so the box height — and therefore the
	// hints row's screen position — stays constant regardless of which view is
	// active or how many rows it has.
	content := lg.JoinVertical(lg.Left, chromeRow, "", a.activeView())
	content = lg.Place(innerW, innerH, lg.Left, lg.Top, content)
	boxed := bodyBorderStyle.Width(max(a.width, 1)).Render(content)

	parts := []string{boxed, "", hints}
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
	case ViewFoodForm:
		if a.foodForm != nil {
			return a.foodForm.View()
		}
	case ViewImport:
		return a.importView.View()
	}
	return ""
}

func (a App) activeChrome() Chrome {
	switch a.current {
	case ViewDashboard:
		return a.dashboard.Chrome()
	case ViewFoods:
		return a.foods.Chrome()
	case ViewFoodForm:
		if a.foodForm != nil {
			return a.foodForm.Chrome()
		}
	case ViewImport:
		return a.importView.Chrome()
	}
	return defaultChrome()
}

func (a App) activeCursor() *tea.Cursor {
	switch a.current {
	case ViewFoods:
		return a.foods.Cursor()
	case ViewFoodForm:
		if a.foodForm != nil {
			return a.foodForm.Cursor()
		}
	case ViewDashboard:
		return a.dashboard.Cursor()
	case ViewImport:
		return a.importView.Cursor()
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
	case ViewFoodForm:
		if a.foodForm != nil {
			return a.foodForm.Keybindings()
		}
	case ViewImport:
		return a.importView.Keybindings()
	}
	return nil
}

func (a App) helpTitle() string {
	switch a.current {
	case ViewDashboard:
		return "Dashboard"
	case ViewFoods:
		return "Foods"
	case ViewFoodForm:
		if a.foodForm != nil && a.foodForm.original != nil {
			return "Edit food"
		}
		return "New food"
	case ViewImport:
		return "Import"
	}
	return "Help"
}
