package tui

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/rafael-takahashi/boba/api"
	"github.com/rafael-takahashi/boba/domain"
	"github.com/rafael-takahashi/boba/units"
)

const searchDebounce = 300 * time.Millisecond

// View-local messages for the import picker. The generation counter (gen) is the
// debounce guard: each keystroke bumps it, so a stale timer fire or a late
// network response whose gen no longer matches is simply dropped.
type debounceElapsedMsg struct{ gen int }

type searchResultsMsg struct {
	gen   int
	foods []domain.Food
}

// pingResultMsg carries the outcome of the startup reachability probe. A nil err
// means online; a *api.StatusError means the server answered non-200; any other
// error is a transport failure (offline).
type pingResultMsg struct{ err error }

// sourceStatus is the resolved state of the food source, shown as the chrome dot.
type sourceStatus int

const (
	statusUnknown sourceStatus = iota // probe in flight
	statusOnline
	statusOffline // transport failure — never reached the server
	statusUnauthorized
	statusRateLimited
	statusError // server answered, but with an unexpected status
)

// statusFromCode maps an HTTP status the server actually returned to a dot
// state. Presentation lives here in the TUI; the api layer only carries codes.
func statusFromCode(code int) sourceStatus {
	switch code {
	case http.StatusUnauthorized, http.StatusForbidden:
		return statusUnauthorized
	case http.StatusTooManyRequests:
		return statusRateLimited
	default:
		return statusError
	}
}

type searchFailedMsg struct {
	gen int
	err error
}

type importModel struct {
	source      api.FoodSource
	query       string
	results     []domain.Food
	cursor      int
	windowStart int
	contentH    int
	contentW    int
	gen         int
	loading     bool
	err         error
	status      sourceStatus
}

func newImportModel(source api.FoodSource) importModel {
	return importModel{source: source}
}

func (m importModel) Init() tea.Cmd { return pingCmd(m.source) }

func (m importModel) Update(msg tea.Msg) (importModel, tea.Cmd) {
	switch msg := msg.(type) {
	case contentSizeMsg:
		m.contentH = msg.height
		m.contentW = msg.width

	case debounceElapsedMsg:
		if msg.gen != m.gen {
			return m, nil
		}
		query := strings.TrimSpace(m.query)
		if query == "" {
			return m, nil
		}
		m.loading = true
		m.err = nil
		return m, searchCmd(m.source, query, m.gen)

	case pingResultMsg:
		var se *api.StatusError
		switch {
		case msg.err == nil:
			m.status = statusOnline
		case errors.As(msg.err, &se):
			m.status = statusFromCode(se.Code)
		default:
			m.status = statusOffline
		}
		return m, nil

	case searchResultsMsg:
		if msg.gen != m.gen {
			return m, nil
		}
		m.results = msg.foods
		m.loading = false
		m.cursor = 0
		m.windowStart = 0
		return m, nil

	case searchFailedMsg:
		if msg.gen != m.gen {
			return m, nil
		}
		m.err = msg.err
		m.loading = false
		return m, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			return m, func() tea.Msg { return backFromImportMsg{} }
		case "enter":
			if len(m.results) == 0 {
				return m, nil
			}
			picked := m.results[m.cursor]
			return m, func() tea.Msg { return openFoodFormMsg{seed: &picked} }
		case "up":
			if len(m.results) == 0 {
				return m, nil
			}
			if m.cursor > 0 {
				m.cursor--
			} else {
				m.cursor = len(m.results) - 1
			}
			m.windowStart = windowStart(m.cursor, m.windowStart, m.windowSize())
			return m, nil
		case "down":
			if len(m.results) == 0 {
				return m, nil
			}
			if m.cursor < len(m.results)-1 {
				m.cursor++
			} else {
				m.cursor = 0
			}
			m.windowStart = windowStart(m.cursor, m.windowStart, m.windowSize())
			return m, nil
		case "backspace":
			if len(m.query) > 0 {
				_, size := utf8.DecodeLastRuneInString(m.query)
				m.query = m.query[:len(m.query)-size]
				if strings.TrimSpace(m.query) == "" {
					m.clearResults()
					return m, nil
				}
				return m, m.queryChanged()
			}
			return m, nil
		default:
			if utf8.RuneCountInString(m.query) >= maxSearchLength {
				return m, nil
			}
			if msg.Text != "" {
				m.query += msg.Text
				return m, m.queryChanged()
			}
			return m, nil
		}
	}
	return m, nil
}

func (m *importModel) reset() {
	m.query = ""
	m.status = statusUnknown
	m.clearResults()
}

func (m *importModel) clearResults() {
	m.gen++
	m.loading = false
	m.results = nil
	m.err = nil
	m.cursor = 0
	m.windowStart = 0
}

// queryChanged bumps the debounce generation and schedules a timer; only the
// latest generation's timer survives to fire a search (see debounceElapsedMsg).
func (m *importModel) queryChanged() tea.Cmd {
	m.gen++
	gen := m.gen
	return tea.Tick(searchDebounce, func(time.Time) tea.Msg {
		return debounceElapsedMsg{gen: gen}
	})
}

func pingCmd(source api.FoodSource) tea.Cmd {
	return func() tea.Msg {
		return pingResultMsg{err: source.Ping(context.Background())}
	}
}

func searchCmd(source api.FoodSource, query string, gen int) tea.Cmd {
	return func() tea.Msg {
		foods, err := source.Search(context.Background(), query)
		if err != nil {
			return searchFailedMsg{gen: gen, err: err}
		}
		return searchResultsMsg{gen: gen, foods: foods}
	}
}

func (m importModel) View() string {
	return m.frame(m.renderBody())
}

func (m importModel) Chrome() Chrome {
	left := chromeTitleStyle.Render("Import") +
		chromeBorderStyle.Render(" · ") +
		chromeSubtitleStyle.Render("FoodData Central")

	dot, label := m.statusDot()
	right := dot.Render("● ") +
		chromeSubtitleStyle.Render(label+" · api.nal.usda.gov/fdc/v1")
	return Chrome{Left: left, Right: right}
}

// statusDot maps the resolved source status to the chrome indicator's color and
// label. Unknown means the startup probe hasn't resolved yet.
func (m importModel) statusDot() (lg.Style, string) {
	switch m.status {
	case statusOnline:
		return chromeOnlineDot, "online"
	case statusOffline:
		return chromeOfflineDot, "offline"
	case statusUnauthorized:
		return chromeWarnDot, "unauthorized"
	case statusRateLimited:
		return chromeWarnDot, "rate limited"
	case statusError:
		return chromeOfflineDot, "error"
	default:
		return chromeSubtitleStyle, "connecting…"
	}
}

func (m importModel) Cursor() *tea.Cursor {
	x := lg.Width(searchPrefix) + lg.Width(m.query) - 1
	return tea.NewCursor(contentOriginX+x, contentOriginY)
}

func (m importModel) Keybindings() []KeyHint {
	return []KeyHint{
		{Key: "↑/↓", Label: "select"},
		{Key: "⏎", Label: "use"},
		{Key: "esc", Label: "back"},
	}
}

// --- helpers ---

// frame wraps the fixed import chrome (breadcrumb, search row, preview panel)
// around the body region. Calling it with an empty data region —
// m.renderTable(nil) — yields the fixed-chrome height that windowSize measures
// against, so the scroll window stays in sync with what's drawn.
func (m importModel) frame(body string) string {
	return lg.JoinVertical(lg.Left,
		m.renderSearchRow(),
		"",
		body,
		"",
		m.renderPreview(),
	)
}

func (m importModel) renderSearchRow() string {
	var status string
	switch {
	case m.loading:
		status = searchCountStyle.Render("· searching…")
	case len(m.results) > 0:
		status = searchCountStyle.Render(fmt.Sprintf("· %d results", len(m.results)))
	}
	return lg.JoinHorizontal(lg.Top,
		searchLabelStyle.Render("Search:"), "  ",
		searchPromptStyle.Render("/"), " ",
		searchQueryStyle.Render(m.query),
		"   ",
		status,
	)
}

// renderBody is the region between the search row and the preview: the windowed
// results table, or a status line when there's nothing to show.
func (m importModel) renderBody() string {
	switch {
	case m.err != nil:
		return importSubText.Render("error: " + m.err.Error())
	case m.loading:
		return importSubText.Render("searching…")
	case strings.TrimSpace(m.query) == "":
		return importSubText.Render("type to search foods")
	case len(m.results) == 0:
		return importSubText.Render("no matches")
	}
	return m.renderTable(m.tableRows())
}

func (m importModel) renderTable(dataRows []string) string {
	const tableW = foodColName + foodColKcal + foodColPro + foodColCar + foodColFat
	rule := entrySepStyle.Render("  " + strings.Repeat("─", tableW+4))

	header := lg.JoinHorizontal(lg.Top,
		foodColIndent,
		entryHeaderStyle.Width(foodColName).Render("Name"),
		entryHeaderStyle.Align(lg.Right).Width(foodColKcal).Render("Calories"),
		entryHeaderStyle.Align(lg.Right).Width(foodColPro).Render("Protein"),
		entryHeaderStyle.Align(lg.Right).Width(foodColCar).Render("Carbs"),
		entryHeaderStyle.Align(lg.Right).Width(foodColFat).Render("Fat"),
	)

	rows := append([]string{rule, header, rule}, dataRows...)
	return lg.JoinVertical(lg.Left, rows...)
}

// tableRows renders the visible slice of results as table rows, padded with
// blank rows to a constant window height so the preview panel stays pinned to
// the bottom regardless of how many results match.
func (m importModel) tableRows() []string {
	size := m.windowSize()
	start := m.windowStart
	end := min(start+size, len(m.results))
	visible := m.results[start:end]

	rows := make([]string, 0, size)
	for i, f := range visible {
		// FDC names run long; cap at the column width to match the food form's
		// 64-char name limit (foodNameMax) and keep the table aligned.
		name := ansi.Truncate(f.Name, foodColName, "…")
		cal := f.Calories.ToStringWithUnit(units.Kcal)
		pro := f.Protein.ToStringWithUnit(units.Gram)
		car := f.Carbs.ToStringWithUnit(units.Gram)
		fat := f.Fat.ToStringWithUnit(units.Gram)

		if start+i == m.cursor {
			row := lg.JoinHorizontal(lg.Top,
				entrySelCursor.Render("  ▸ "),
				entrySelNameStyle.Width(foodColName).Render(name),
				entrySelKcalStyle.Align(lg.Right).Width(foodColKcal).Render(cal),
				entrySelCellStyle.Align(lg.Right).Width(foodColPro).Render(pro),
				entrySelCellStyle.Align(lg.Right).Width(foodColCar).Render(car),
				entrySelCellStyle.Align(lg.Right).Width(foodColFat).Render(fat),
			)
			rows = append(rows, row)
			continue
		}
		row := lg.JoinHorizontal(lg.Top,
			foodColIndent,
			entryRowFgStyle.Width(foodColName).Render(name),
			entryRowFgStyle.Align(lg.Right).Width(foodColKcal).Render(cal),
			entryRowFgStyle.Align(lg.Right).Width(foodColPro).Render(pro),
			entryRowFgStyle.Align(lg.Right).Width(foodColCar).Render(car),
			entryRowFgStyle.Align(lg.Right).Width(foodColFat).Render(fat),
		)
		rows = append(rows, row)
	}
	for pad := size - len(visible); pad > 0; pad-- {
		rows = append(rows, "")
	}
	return rows
}

func (m importModel) renderPreview() string {
	width := max(m.contentW, 20)
	const label = " preview "
	dashes := max(width-lg.Width(label)-2, 0)
	rule := entrySepStyle.Render("─ ") +
		previewRuleLabel.Render("preview") +
		entrySepStyle.Render(" "+strings.Repeat("─", dashes))

	if m.loading || m.cursor < 0 || m.cursor >= len(m.results) {
		return rule
	}
	f := m.results[m.cursor]

	name := previewNameStyle.Render(f.Name)
	per := previewMetaStyle.Render("per 100g")

	bars := lg.JoinHorizontal(lg.Top,
		macroPreviewBar(f.Protein, "protein", colorProtein),
		previewMetaStyle.Render("   ·   "),
		macroPreviewBar(f.Carbs, "carbs", colorCarbs),
		previewMetaStyle.Render("   ·   "),
		macroPreviewBar(f.Fat, "fat", colorFat),
	)

	return lg.JoinVertical(lg.Left, rule, "", name, per, "", bars)
}

func (m importModel) windowSize() int {
	chromeH := lg.Height(m.frame(m.renderTable(nil)))
	return max(1, m.contentH-chromeH)
}
