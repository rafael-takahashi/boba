# Boba — TODO

Grouped by the spec's milestones. Each task is sized for roughly an evening of work.

## How to read this

- M1 is all plumbing — no feature to show until it's done. Push through.
- You can ship at M4. Everything in M5 and M6 is optional.
- Don't try to see all 23 at once. Focus on the current milestone.

---

## M1 — Scaffold

- [X] **Scaffold packages and main.go.** Create `tui/`, `tui/views/`, `tui/components/`, `db/`, `api/`, `config/`. Write a `main.go` that constructs `tui.App` and runs `tea.NewProgram`. No real logic — just skeleton that compiles and runs.
- [X] **Root model with `ViewID` enum + placeholder children.** `tui/app/app.go`: enum (Dashboard, Foods), root `Model` holding current ViewID and child models. Update delegates to active child; View renders the active child's string. Children are placeholders. Verify switching with hardcoded keys.
- [X] **Modal/overlay pattern in root model.** `modal` field on root (nil unless overlay active). Messages route to modal first; dismiss on `dismissModalMsg`. Render: dim active view's body and overlay modal centered via `lipgloss.Place`. Needed for Quick-Add.
- [X] **Root status bar (mode chip, DB path, version).** Per design: bottom bar on every screen. Mode chip (NORMAL/INSERT/FOODS) driven by each view's `Mode()` method. Composed by root after child `View()` output.
- [X] **SQLite connection + embedded migrations.** `db/db.go`: open SQLite via `modernc.org/sqlite`, run embedded migrations (`//go:embed`) on startup. `db.Store` wraps `*sql.DB`, injected into views.
- [X] **Config loading.** `config/config.go`: read `~/.config/boba/config.toml` (fixed path). Flat schema — just the four target fields (calories/protein/carbs/fat) in grams. Create defaults if missing. Hand-rolled `key = int` parser, no TOML lib dependency.

## M2 — Foods CRUD

- [X] **sqlc setup and foods queries.** Install sqlc, write `sqlc.yaml`, `db/query/foods.sql` with list/search/get/insert/update/delete. Generate `db/sqlc/`. Verify with a one-off `go run` that inserts a row.
- [X] **Foods view: table + DB-backed + search filter.** `tui/views/foods/foods.go` using Bubbles `table`. List loaded via `tea.Cmd` (`foodsLoadedMsg`). `/` enters search mode, typing filters, esc exits.
- [ ] **Add/Edit food form.** Inline form (replaces table) with Name/Cal/Protein/Carbs/Fat using Bubbles `textinput`. Tab cycles fields. Validate: numeric ≥ 0, name unique. Enter saves via `tea.Cmd`. Edit uses same form prefilled.
- [ ] **Delete food with confirm dialog.** Generic `tui/components/confirm.go` (yes/no, returns msg). Used from Foods on `d`. Block if food referenced by any entry (DB-level FK check).

## M3 — Entries + Quick-Add

- [ ] **sqlc entries queries.** `db/query/entries.sql`: list-for-date (joined with foods), insert, update, delete. Generate code. List query returns food name + macros so views don't join in Go.
- [ ] **Quick-Add overlay step 1 (food search).** `tui/views/logentry/` as a modal model. Bubbles `textinput`. Live fuzzy match against foods, top result selected, j/k or ↑/↓ moves, enter → step 2. Esc dismisses.
- [ ] **Quick-Add overlay step 2 (grams) + save.** Second `textinput` (numeric). Enter saves entry via `tea.Cmd`, emits `entrySavedMsg`, dismisses overlay. Root sees the save and triggers dashboard reload. Esc returns to step 1.
- [ ] **Edit/Delete entry from dashboard.** `e` opens Quick-Add prefilled with selected entry. `d` opens confirm; on yes deletes via `tea.Cmd` and reloads. Re-uses the same Quick-Add modal.

## M4 — Dashboard & Macros

- [ ] **Dashboard layout.** `tui/views/dashboard/dashboard.go`: header with date and brand glyph, macro progress bars area, entries table, "remaining today" summary line. Layout via Lip Gloss joins. Hardcoded data first.
- [ ] **Compute today's totals + macro bars.** Compute kcal/protein/carbs/fat totals from today's entries (SQL or Go — pick one). Build `macro_bar` component with per-macro color per design (calories=amber, protein=amber-2, carbs=amber-3, fat=sage). Show current/target/percent.

## M5 — Polish

- [ ] **styles.go with full design palette.** Per-package `styles.go` defining Lip Gloss styles for the design tokens (amber/amber-2/amber-3/cream/sage/fg-dim/fg-mute/fg-faint/border/selbg). Use `AdaptiveColor` where it makes sense.
- [ ] **Preview pane in Foods view.** Below the table, show the selected row's full detail (name, created date, edit count, per-100g macro mini-bars) per design screen 03. Updates as cursor moves.
- [ ] **Help (?) overlay.** Global overlay listing keybindings for the current view. Press `?` from any non-modal view; any key dismisses. Same modal pattern as Quick-Add. Each view exposes `Keybindings()`.
- [ ] **Date navigation (`t`).** Dashboard tracks "viewed date" (default today). `t` opens picker overlay or inline input. h/l (or ←/→) shift by one day. Reloads entries; header date updates.
- [ ] **Error status line.** `errMsg` type. Root catches and stores last error on Model. Status bar renders a red error line above itself when present. Any keypress dismisses. Used by DB `tea.Cmd`s for non-blocking surface.
- [ ] **In-app config editing.** Settings view (`,` or `:` keybind) with Bubbles `textinput` per target field, prefilled from current `Config`. On save: call `config.Save()` and refresh in-memory targets. Avoids hand-editing `~/.config/boba/config.toml`.
- [ ] **Get missing design screens from Claude Design.** Current bundle only has 3 screens. Request: Quick-Add step 2 (grams), Help overlay, Add/Edit food form, Date picker, Error state.

## M6 — Open Food Facts (nice-to-have)

- [ ] **Open Food Facts API client.** `api/openfoodfacts.go`: `Search(ctx, query)` hitting `https://world.openfoodfacts.org/cgi/search.pl?json=1`. Parse `product_name` + `energy-kcal_100g` + `proteins_100g` + `carbohydrates_100g` + `fat_100g`. Return first ~5 results.
- [ ] **OFF search prompt + import flow.** When Quick-Add step 1 has zero local matches: show `[s] search Open Food Facts  [n] create manually  [esc] cancel`. On `s`: spinner → results list → pick → save to local `foods` → loop back to step 1 with it selected.