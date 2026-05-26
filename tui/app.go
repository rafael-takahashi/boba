package tui

import (
	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/rafael-takahashi/boba/config"
	"github.com/rafael-takahashi/boba/db"
	"github.com/rafael-takahashi/boba/tui/msgs"
	"github.com/rafael-takahashi/boba/tui/views/dashboard"
	"github.com/rafael-takahashi/boba/tui/views/foods"
)

type ViewID int

const (
	ViewDashboard ViewID = iota
	ViewFoods
)

type App struct {
	current       ViewID
	dashboard     dashboard.Model
	foods         foods.Model
	modal         Modal
	width, height int
	store         *db.Store
	dbPath        string
	version       string
	targets       config.Targets
}

func NewApp(store *db.Store, dbPath, version string, targets config.Targets) App {
	return App{
		current:   ViewDashboard,
		dashboard: dashboard.New(),
		foods:     foods.New(store),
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
	if ws, ok := msg.(tea.WindowSizeMsg); ok {
		a.width, a.height = ws.Width, ws.Height
		a.dashboard, _ = a.dashboard.Update(ws)
		a.foods, _ = a.foods.Update(ws)
		return a, nil
	}

	if _, ok := msg.(msgs.BackToDashboardMsg); ok {
		a.current = ViewDashboard
		return a, nil
	}

	if a.modal != nil {
		if _, ok := msg.(dismissModalMsg); ok {
			a.modal = nil
			return a, nil
		}
		var cmd tea.Cmd
		a.modal, cmd = a.modal.Update(msg)
		return a, cmd
	}

	if k, ok := msg.(tea.KeyMsg); ok {
		switch k.String() {
		case "ctrl+c":
			return a, tea.Quit
		case "f":
			a.current = ViewFoods
			return a, a.foods.Init()
		case "m":
			a.modal = debugModal{}
			return a, a.modal.Init()
		}
	}

	var cmd tea.Cmd
	switch a.current {
	case ViewDashboard:
		a.dashboard, cmd = a.dashboard.Update(msg)
	case ViewFoods:
		a.foods, cmd = a.foods.Update(msg)
	}
	return a, cmd
}

func (a App) View() tea.View {
	body := a.activeView()
	bar := a.statusBar()
	bodyHeight := a.height - lg.Height(bar)
	bodyFilled := lg.Place(a.width, bodyHeight, lg.Left, lg.Top, body)
	full := lg.JoinVertical(lg.Left, bodyFilled, bar)

	if a.modal == nil {
		v := tea.NewView(full)
		if a.current == ViewFoods {
			v.Cursor = a.foods.Cursor()
		}
		return v
	}

	overlay := a.modal.View()
	modalW, modalH := lg.Width(overlay), lg.Height(overlay)
	composed := lg.NewCompositor(
		lg.NewLayer(full).Z(0),
		lg.NewLayer(overlay).
			X((a.width-modalW)/2).
			Y((a.height-modalH)/2).
			Z(1),
	).Render()
	return tea.NewView(composed)
}

func (a App) activeView() string {
	switch a.current {
	case ViewDashboard:
		return a.dashboard.View()
	case ViewFoods:
		return a.foods.View()
	}
	return ""
}
