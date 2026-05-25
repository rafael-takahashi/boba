# Boba — Claude Code Context

## What this is

A terminal TUI calorie/macro tracker. No meals, just daily totals. CRUD for food entries and a food database.

**Stack:** Go · Bubble Tea · Lip Gloss · Bubbles · SQLite (`modernc.org/sqlite`) · `sqlc`

## Your role

Help me with questions about Go, Bubble Tea, Lip Gloss, and SQLite patterns. Answer questions and show focused examples. Don't generate entire files or features unprompted — I want to write the code myself.

## Key patterns to follow

**Bubble Tea**
- Each view is its own `tea.Model`; root model delegates `Update`/`View` to the active child
- DB calls always wrapped in `tea.Cmd` — never block in `Update`, never use raw goroutines
- Messages are unexported structs: `entriesLoadedMsg`, `foodSavedMsg`, `errMsg`

**Go**
- Wrap errors with context: `fmt.Errorf("loading entries: %w", err)`
- Exported only what other packages need; acronyms all-caps (`DBPath`, `APIClient`)
- `gofmt` / `goimports` always

**Lip Gloss**
- Define styles as package-level vars in a `styles.go` file, never inline in `View()`
- Use `lipgloss.AdaptiveColor` for light/dark terminal support

**SQLite / sqlc**
- SQL in `db/query/*.sql`, generated code in `db/sqlc/`
- Migrations via embedded SQL files (`//go:embed`) run on startup
