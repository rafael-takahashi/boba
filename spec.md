# Boba — Calorie Tracker TUI

> A blazing-fast terminal UI for tracking daily macros. No mouse. No browser. No friction.

---

## Problem Statement

Graphical calorie trackers (web/mobile) are slow. Every entry requires navigation, tapping, waiting. Power users who live in the terminal shouldn't have to leave it to log a meal. Boba brings macro tracking to the terminal the same way `k9s`, `lazygit`, and `htop` brought cluster management and git workflows there — keyboard-first, instant, always available.

---

## Goals

- Log food intake in seconds without leaving the terminal
- Track daily totals for calories, protein, carbs, and fats
- Manage a personal food database (CRUD)
- Never require a mouse

---

## Non-Goals

- Meal planning or meal grouping
- Recipe management
- Social features
- Mobile or web interface
- Barcode scanning (nice-to-have, out of scope for v1)

---

## Tech Stack

| Layer | Choice | Reason |
|---|---|---|
| Language | Go | Fast compilation, single binary, great CLI ecosystem |
| TUI framework | [Bubble Tea](https://github.com/charmbracelet/bubbletea) | Elm-architecture TUI, composable, well-maintained |
| Styling | [Lip Gloss](https://github.com/charmbracelet/lipgloss) | Declarative terminal styling, pairs with Bubble Tea |
| Input components | [Bubbles](https://github.com/charmbracelet/bubbles) | Textinput, table, list, spinner out of the box |
| Database | SQLite (via `modernc.org/sqlite`) | Embedded, zero-dependency, single file, portable |
| ORM / query | `sqlc` + raw SQL | Type-safe, no magic, easy to audit |
| Food API (nice-to-have) | Open Food Facts REST API | Free, no key required, huge database |

---

## Data Model

### Numeric storage convention

All macros and calories values are stored as **integer tenths** (fixed-point) to avoid floating-point error in computed totals.

**The convention is end-to-end, not just at the database boundary.** Once a value enters the system it stays in tenths through every layer — sqlc-generated rows, in-memory totals, computed entry macros, targets, the `units.Tenths` type. The ×10 conversion happens **only at input boundaries** (config file, user-typed forms, external APIs) and the ÷10 conversion happens **only at display boundaries** (view layer rendering).

This means a Go function deeper than the view that takes an `int` representing grams is wrong — it should take a `units.Tenths`.

| Logical value          | Stored as          | Unit              |
|------------------------|--------------------|-------------------|
| 8.5 g protein / 100g   | `protein = 85`     | tenths of a gram  |
| 296 kcal / 100g        | `calories = 2960`  | tenths of a kcal  |

### `foods` table

```sql
CREATE TABLE foods (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    name        TEXT    NOT NULL UNIQUE,
    calories    INTEGER NOT NULL,  -- tenths of a kcal, per 100g
    protein     INTEGER NOT NULL,  -- tenths of a gram, per 100g
    carbs       INTEGER NOT NULL,  -- tenths of a gram, per 100g
    fat         INTEGER NOT NULL,  -- tenths of a gram, per 100g
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

### `entries` table

```sql
CREATE TABLE entries (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    food_id     INTEGER NOT NULL REFERENCES foods(id),
    grams       INTEGER NOT NULL,  -- tenths of a gram
    logged_at   DATE    NOT NULL DEFAULT (date('now')),
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX entries_logged_at_idx ON entries(logged_at);
CREATE INDEX entries_food_id_idx   ON entries(food_id);
```

Macros for an entry are always computed, never stored: `(food.macro * entry.grams) / 1000` → result in tenths of a gram (or tenths of a kcal for calories). Pure integer math, no rounding error.

---

## Application Structure

```
boba/
├── main.go
├── cmd/
│   └── root.go           # Cobra root command (or direct bubbletea start)
├── tui/                  # single Bubble Tea package — flat, no subdirs
│   ├── app.go            # Root model, view routing, modal handling
│   ├── dashboard.go      # Today's summary + entry list
│   ├── food.go           # Food browser view (list + search)
│   ├── food_form.go      # Add/edit food form
│   ├── log_entry.go      # Quick-add flow (M3)
│   ├── confirm.go        # Generic confirm dialog (M2)
│   ├── macro_bar.go      # Progress bar per macro (M4)
│   ├── modal.go          # Modal interface + dismiss
│   ├── msgs.go           # Cross-view messages
│   ├── status.go         # Status struct + Statuser
│   ├── statusbar.go      # Bottom status bar
│   └── styles.go         # Shared Lip Gloss styles
├── food/                 # Food domain (type + Repository interface)
├── db/                   # SQLite-backed Repository impls
│   ├── store.go          # Connection + migrations
│   ├── food.go           # Implements food.Repository
│   └── entries.go        # Entries queries
├── api/
│   └── openfoodfacts.go  # Optional external food lookup
└── config/
    └── config.go         # Daily macro targets (fixed config path)
```

---

## Views & UX Flows

### 1. Dashboard (default view)

Displayed on launch. Shows:

```
┌─ boba ──────────────────────────────────────────── 2025-05-25 ─┐
│                                                                  │
│  Calories   1,420 / 2,000  ████████████░░░░░░░░░  71%          │
│  Protein      87g / 150g   ███████░░░░░░░░░░░░░░  58%          │
│  Carbs       160g / 250g   ████████████░░░░░░░░░  64%          │
│  Fat          45g / 65g    █████████████░░░░░░░░  69%          │
│                                                                  │
│  Today's entries                                                 │
│  ──────────────────────────────────────────────────────────     │
│  ▸ Oats, 80g          296 kcal   8g P   54g C    5g F          │
│    Rice, 200g         260 kcal   5g P   57g C    0g F          │
│    Chicken breast, 150g 165 kcal  31g P    0g C    4g F        │
│                                                                  │
│  [a] add  [d] delete  [e] edit  [f] foods  [?] help  [q] quit  │
└──────────────────────────────────────────────────────────────────┘
```

**Keybindings:**

| Key | Action |
|-----|--------|
| `a` | Open quick-add entry flow |
| `d` | Delete selected entry (with confirm) |
| `e` | Edit selected entry |
| `f` | Open food database view |
| `↑/↓` or `j/k` | Navigate entry list |
| `t` | Jump to a different date |
| `q` / `Ctrl+C` | Quit |

---

### 2. Quick-Add Entry Flow

Triggered by `a`. A two-step inline form — no new screen needed:

**Step 1 — Search food:**
```
Add entry › food: rice_
                  ──────────────────
                  ▸ Rice, white (per 100g)
                    Rice, brown (per 100g)
                    Rice cakes (per 100g)
                  [↑↓] select  [enter] pick  [esc] cancel
```

Fuzzy search over local food DB first. If no results, offer to search Open Food Facts (nice-to-have).

**Step 2 — Enter grams:**
```
Add entry › Rice, white › grams: 200_
                                  [enter] confirm  [esc] back
```

Single number input. On confirm, entry is saved and dashboard updates immediately.

**Total keystrokes for "200g of rice":** `a` → `rice` → `↓` → `Enter` → `200` → `Enter`. Done.

---

### 3. Food Database View

```
┌─ Foods ───────────────────────────────────────────────────────┐
│  Search: chicken_                                              │
│  ──────────────────────────────────────────────────────────   │
│  Name                  kcal/100g   Protein   Carbs   Fat     │
│  ▸ Chicken breast         165        31g       0g     4g     │
│    Chicken thigh          209        26g       0g    13g     │
│    Chicken liver          172        26g       1g     6g     │
│                                                               │
│  [a] add  [e] edit  [d] delete  [/] search  [esc] back       │
└───────────────────────────────────────────────────────────────┘
```

**Add/Edit food form** (inline, replaces table):
```
Name:     _________________
Cal/100g: _________________
Protein:  _________________
Carbs:    _________________
Fat:      _________________

[enter] save  [esc] cancel
```

Tab moves between fields. Validation: all numeric fields must be ≥ 0.

---

## Configuration

Stored at `~/.config/boba/config.toml`. The database lives at a fixed path (`~/.local/share/boba/boba.db`) and is not configurable.

```toml
calories = 2000
protein  = 150
carbs    = 250
fat      = 65
```

Targets are in **grams** (whole units, human-readable). Internally they're multiplied by 10 to match the tenths-storage convention; the conversion is transparent to the user.

Targets are purely cosmetic — they drive the progress bars. No hard limits or warnings.

---

## Nice-to-Have: Open Food Facts Integration

When a food search returns no local results:

```
No local results for "quinoa".
[s] search Open Food Facts  [n] create manually  [esc] cancel
```

On `s`, hit `https://world.openfoodfacts.org/cgi/search.pl?search_terms=quinoa&json=1`, parse the first few results, let user pick one. Imported food is saved to local DB automatically.

Fields mapped: `product_name` → `name`, `energy-kcal_100g`, `proteins_100g`, `carbohydrates_100g`, `fat_100g`.

---

## State Machine

```
         ┌──────────────┐
    ┌───▶│  Dashboard   │◀────────────────┐
    │    └──────┬───────┘                 │
    │           │ a/e/d/f                 │
    │    ┌──────▼──────────────────────┐  │
    │    │     Quick-Add Entry         │──┘ (on save/cancel)
    │    │  [SearchFood → EnterGrams]  │
    │    └─────────────────────────────┘
    │
    │    ┌──────────────┐
    └────│  Food DB     │  (f from dashboard)
         │  [List/Form] │
         └──────────────┘
```

Top-level model holds a `currentView` enum. Each view is its own `tea.Model`. The root model delegates `Update` and `View` to the active child model, and handles global keys (`q`, `?`).

---

## Error Handling

- DB errors surface as a non-blocking status line at the bottom of the dashboard (red, dismissible with any key)
- API errors (Open Food Facts) show inline in the search view: "Could not reach Open Food Facts. Check connection."
- Invalid form inputs show inline validation below the field, block submission

---

## Milestones

| # | Milestone | Scope |
|---|-----------|-------|
| 1 | **Scaffold** | Project layout, DB init, migrations, config loading |
| 2 | **Food CRUD** | Food DB view, add/edit/delete, list with search |
| 3 | **Entry CRUD** | Quick-add flow, dashboard with today's entries |
| 4 | **Macros & Progress** | Progress bars, totals computed from entries |
| 5 | **Polish** | Keybinding help overlay, date navigation, error UX |
| 6 | **OFF Integration** | Open Food Facts search & import |

---

## Out of Scope (v1)

- Export to CSV/JSON (can add later via `boba export`)
- Charts / history graphs (could use `termenv` sparklines in v2)
- Syncing across machines
- Units other than grams (ml, oz) — grams only for v1
