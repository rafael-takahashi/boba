package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/rafael-takahashi/boba/food"
	"github.com/rafael-takahashi/boba/units"
)

// offResult is a stubbed openfoodfacts.org search hit. Replaced when api/
// gets a real client.
type offResult struct {
	product      string
	brand        string
	calories     units.Tenths // per 100g, tenths-kcal
	protein      units.Tenths // per 100g, tenths-g
	carbs        units.Tenths
	fat          units.Tenths
	nutri        string // A/B/C/D/E
	code         string
	lastVerified string
	completeness int
}

func (r offResult) toFood() food.Food {
	return food.Food{
		Name:     r.product,
		Calories: r.calories,
		Protein:  r.protein,
		Carbs:    r.carbs,
		Fat:      r.fat,
	}
}

const (
	offFieldSearch = iota
	offFieldBarcode
)

type importOFFModel struct {
	inputs   []textinput.Model
	focused  int
	results  []offResult
	cursor   int
	width    int
	height   int
}

func newImportOFFModel() importOFFModel {
	search := textinput.New()
	search.Prompt = "/ "
	search.Placeholder = "oat milk"
	search.SetWidth(30)

	barcode := textinput.New()
	barcode.Prompt = ""
	barcode.Placeholder = "scan or paste"
	barcode.SetWidth(20)

	return importOFFModel{
		inputs:  []textinput.Model{search, barcode},
		focused: offFieldSearch,
		results: stubOFFResults(),
	}
}

// stubOFFResults: hardcoded fixture matching design Screen 07. Replace with
// a real api.openfoodfacts.org client.
func stubOFFResults() []offResult {
	return []offResult{
		{product: "Oatly Barista Edition", brand: "Oatly", calories: 590, protein: 10, carbs: 64, fat: 30, nutri: "B", code: "7394376616105", lastVerified: "2025-09-12", completeness: 84},
		{product: "Oat Drink, Organic", brand: "Provamel", calories: 470, protein: 10, carbs: 65, fat: 16, nutri: "A", code: "5411188126331", lastVerified: "2025-08-04", completeness: 91},
		{product: "Oat Milk Original", brand: "Alpro", calories: 460, protein: 10, carbs: 65, fat: 15, nutri: "B", code: "5411188101086", lastVerified: "2025-10-21", completeness: 88},
		{product: "Haver Drink", brand: "Minor Figures", calories: 540, protein: 14, carbs: 67, fat: 19, nutri: "B", code: "5060595470102", lastVerified: "2025-06-30", completeness: 76},
		{product: "Oat Beverage, Unsweetened", brand: "Pacific Foods", calories: 350, protein: 8, carbs: 65, fat: 9, nutri: "A", code: "0052603054669", lastVerified: "2025-07-19", completeness: 70},
		{product: "Hafermilch Classic", brand: "Berief", calories: 480, protein: 9, carbs: 68, fat: 12, nutri: "B", code: "4019339600337", lastVerified: "2025-05-02", completeness: 65},
		{product: "Oat Milk, Sweetened", brand: "Califia Farms", calories: 530, protein: 6, carbs: 76, fat: 17, nutri: "C", code: "0813636020157", lastVerified: "2025-04-11", completeness: 58},
	}
}

func (m importOFFModel) Init() tea.Cmd {
	return m.inputs[m.focused].Focus()
}

func (m importOFFModel) Update(msg tea.Msg) (importOFFModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			return m, func() tea.Msg { return backToFoodsMsg{} }
		case "enter":
			if len(m.results) == 0 {
				return m, nil
			}
			picked := m.results[m.cursor].toFood()
			return m, tea.Batch(
				func() tea.Msg { return importedFoodMsg{food: picked} },
				func() tea.Msg { return backToFoodsMsg{} },
			)
		case "tab":
			m.cycleFocus(+1)
			return m, m.inputs[m.focused].Focus()
		case "shift+tab":
			m.cycleFocus(-1)
			return m, m.inputs[m.focused].Focus()
		case "down", "j", "ctrl+j":
			if m.cursor < len(m.results)-1 {
				m.cursor++
			}
			return m, nil
		case "up", "k", "ctrl+k":
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil
		}
		var cmd tea.Cmd
		m.inputs[m.focused], cmd = m.inputs[m.focused].Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *importOFFModel) cycleFocus(dir int) {
	m.inputs[m.focused].Blur()
	m.focused = (m.focused + dir + len(m.inputs)) % len(m.inputs)
}

func (m importOFFModel) View() string {
	sep := formBreadcrumbSep.Render(" › ")
	crumbs := formBreadcrumbDim.Render("foods") + sep +
		formBreadcrumbDim.Render("new") + sep +
		formBreadcrumbActive.Render("import")

	searchBox := offFieldBlurred
	if m.focused == offFieldSearch {
		searchBox = offFieldFocused
	}
	barcodeBox := offFieldBlurred
	if m.focused == offFieldBarcode {
		barcodeBox = offFieldFocused
	}
	fields := lg.JoinHorizontal(lg.Top,
		offSubText.Render("search "),
		searchBox.Render(m.inputs[offFieldSearch].View()),
		"   ",
		offSubText.Render("or barcode "),
		barcodeBox.Render(m.inputs[offFieldBarcode].View()),
	)

	table := m.renderTable()
	preview := m.renderPreview()

	return lg.JoinVertical(lg.Left,
		crumbs,
		"",
		fields,
		"",
		table,
		"",
		preview,
	)
}

func (m importOFFModel) renderTable() string {
	header := lg.JoinHorizontal(lg.Top,
		offTableHeader.Render(padR("product", 30)),
		offTableHeader.Render(padR("brand", 16)),
		offTableHeader.Render(padR("kcal/100g", 12)),
		offTableHeader.Render(padR("nutri", 6)),
		offTableHeader.Render("code"),
	)

	rows := []string{header, offSubText.Render(strings.Repeat("·", 78))}
	for i, r := range m.results {
		nameStyle := offRow
		kcalStyle := offRow
		if i == m.cursor {
			nameStyle = offRowSel
			kcalStyle = offRow.Foreground(colorAmber).Bold(true)
		}
		rows = append(rows, lg.JoinHorizontal(lg.Top,
			nameStyle.Render(padR(r.product, 30)),
			offRowMuted.Render(padR(r.brand, 16)),
			kcalStyle.Render(padR(fmt.Sprintf("%s kcal", r.calories.ToString()), 12)),
			nutriBadge(r.nutri).Render(padR(r.nutri, 6)),
			offCodeStyle.Render(r.code),
		))
	}
	return lg.JoinVertical(lg.Left, rows...)
}

func (m importOFFModel) renderPreview() string {
	if len(m.results) == 0 || m.cursor >= len(m.results) {
		return ""
	}
	r := m.results[m.cursor]
	title := offSubText.Render("├─ preview · will populate the new-food form ──┤")
	name := offHeaderText.Render(r.product) + offRowMuted.Render(" · "+r.brand)
	macros := offRow.Render(fmt.Sprintf("kcal/100g %s   ·   protein %sg   ·   carbs %sg   ·   fat %sg",
		r.calories.ToString(), r.protein.ToString(), r.carbs.ToString(), r.fat.ToString()))
	source := offRowMuted.Render("source: ") +
		offCodeStyle.Render(fmt.Sprintf("openfoodfacts.org/product/%s", r.code))
	meta := offRowMuted.Render(fmt.Sprintf("last verified %s · %d%% complete", r.lastVerified, r.completeness))
	return lg.JoinVertical(lg.Left, title, "", name, macros, source, meta)
}

func nutriBadge(letter string) lg.Style {
	switch letter {
	case "A":
		return offNutriA
	case "B":
		return offNutriB
	case "C":
		return offNutriC
	case "D":
		return offNutriD
	case "E":
		return offNutriE
	}
	return offRow
}

func padR(s string, w int) string {
	if lg.Width(s) >= w {
		return s
	}
	return s + strings.Repeat(" ", w-lg.Width(s))
}

func (m importOFFModel) Chrome() Chrome {
	left := chromeTitleStyle.Render("Import") +
		chromeBorderStyle.Render(" · ") +
		chromeSubtitleStyle.Render("openfoodfacts.org")
	right := chromeOnlineDot.Render("● ") +
		chromeSubtitleStyle.Render("online · 3.4M products")
	return Chrome{Left: left, Right: right}
}

func (m importOFFModel) Keybindings() []KeyHint {
	return []KeyHint{
		{Key: "↑↓", Label: "select"},
		{Key: "⏎", Label: "use", Primary: true},
		{Key: "tab", Label: "switch field"},
		{Key: "esc", Label: "back"},
	}
}

func (m importOFFModel) Cursor() *tea.Cursor { return nil }
