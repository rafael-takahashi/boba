# `tui/` — developer guide

The Bubble Tea front-end for boba. This document is for someone who needs to
*maintain* the package or *add a feature* and wants the mental model.

---

## The spine

One root model, `App` (`app.go`), owns everything. It holds the **views** and
at most one **modal**:

```
App
├── current ViewID            ← which view is active (Dashboard | Foods | FoodForm | ImportOFF)
├── dashboard  dashboardModel
├── foods      foodModel
├── foodForm   *foodFormModel  ← nil unless the add/edit form is the active view
├── importOFF  importOFFModel
└── modal      Modal           ← nil, or a centered overlay on top of the view
```

`App.Update` is the switchboard. In order, it:

1. handles `tea.WindowSizeMsg` — stores the size, re-broadcasts a derived
   `contentSizeMsg` to every view (see [Layout](#layout--sizing));
2. handles cross-view control messages (`backToDashboardMsg`, `openModalMsg`,
   `dismissModalMsg`, …);
3. if a modal is open, routes the message to it and returns (the modal has
   focus);
4. handles global keys (`q`/`ctrl+c`, `?` help, and the dashboard-only
   `ctrl+a`/`ctrl+f`);
5. otherwise delegates to the active view's `Update`.

`App.View` composes the frame: a bordered box containing the active view's
chrome row + content, with a hint row underneath. If a modal is open it's
composited centered on top via `lg.NewCompositor` layers.

Everything else in the package is a view, a modal, or a shared render/layout
helper.

---

## Views

A view is a plain struct (`dashboardModel`, `foodModel`, `importOFFModel`). There
is **no `View` interface** — `App` stores the concrete structs and delegates
through `switch a.current` in `activeView`, `activeChrome`, `activeCursor`,
`activeKeybindings`. By convention every view implements the same method set:

| Method | Returns | Purpose |
|---|---|---|
| `Init()` | `tea.Cmd` | startup command (e.g. foods kicks off a DB load) |
| `Update(tea.Msg)` | `(self, tea.Cmd)` | note: returns its **concrete type**, not `tea.Model` |
| `View()` | `string` | the content area (not the surrounding box) |
| `Chrome()` | `Chrome` | the top header bar (`chrome.go`) |
| `Keybindings()` | `[]KeyHint` | drives the footer hint row + the `?` help modal |
| `Cursor()` | `*tea.Cursor` | real terminal cursor position, or `nil` |

`Chrome`/`Chromer` and `KeyHint`/`Keybinder` are named interfaces
(`chrome.go`, `help.go`); only `Keybinder` is actually used *as* an interface
(at the modal boundary in `activeKeybindings`). The rest is duck-typed through
the switches.

Because `Update` returns the concrete type, delegation is
`a.foods, cmd = a.foods.Update(msg)` — no interface boxing, no type assertions.

---

## File layout (every model file)

Each view/modal file follows the same top-to-bottom order, so the lifecycle is
always in the same place and you don't hunt for it among helpers:

1. **interface(s) + message types** — the store seam ([Store
   interfaces](#store-interfaces)) and any view-local messages.
2. **the struct** (+ widget-only consts that belong to it, e.g. the `pick*`
   list-box geometry in `add_entry.go`).
3. **constructor** (`newFoodModel`, …).
4. **store wiring** — the `tea.Cmd` makers that talk to the store
   (`loadFoods`, `insertCmd`, `updateCmd`, `saveCmd`, `loadEntries`).
5. **the skeleton block** — the interface methods, fixed order:
   `Init`, `Update`, `View`, `Chrome`, `Cursor`, `Keybindings`. A model skips
   any it doesn't implement; nothing else reorders.
6. `// --- helpers ---`
7. **everything else** — render helpers, `refresh`/`windowSize`, auxiliary
   types (`macroTotals`, `offResult`) and free functions (`validateNumeric`,
   `padR`).

The rule that keeps it consistent: **an interface method that recurs across
files is skeleton, not helper** — even one-liners like `Cursor()` live in the
block, not scattered below. `confirm.go` and `help.go` are the small cases
(no helpers); they still lead with the skeleton.

This is a convention, not enforced by tooling — hold the line in review.

---

## Secondary screens: two mechanisms (know which is which)

There are **two ways** a secondary screen appears:

1. **Centered overlay — a `Modal`** (`modal.go`).
   App-owned (`a.modal`). Opened with `openModalMsg{modal}`, closed with
   `DismissModal()` → `dismissModalMsg`. While open it has full focus and its
   `Keybindings()` replace the footer. Implemented by: add-entry
   (`add_entry.go`), edit-grams (`edit_entry.go`), `Confirm` (`confirm.go`),
   help (`help.go`).
   *Use this for:* transient, focused interactions drawn on top of a view.

2. **Top-level view — a `ViewID`.**
   App-owned: each view is a field on `App`, switched into with a request
   message and back out with a control message. The food add/edit form
   (`ViewFoodForm`, `foodForm *foodFormModel`) and the OFF import screen
   (`ViewImportOFF`) both work this way. The form is opened with
   `openFoodFormMsg{original}` (nil for add, a food for edit) and torn down on
   `dismissFormMsg` (cancel) or a successful `foodSavedMsg` (App switches back
   to Foods and reloads the list); on a *failed* save, App routes the message
   into the form so it can render the error.
   *Use this for:* a full-screen mode that's a peer of the dashboard/foods.

So a `Modal` is a centered overlay; a top-level view is full-screen and a peer
of foods. Views never own other views — the form is launched from Foods but is
a sibling of it under `App`, so a view's store dependency stays as narrow as the
queries it actually runs (see [Store interfaces](#store-interfaces)).

---

## Messages

Bubble Tea is message-driven; **DB work never blocks `Update`** — it's wrapped
in a `tea.Cmd` that returns a result message (`foodsLoadedMsg`, `foodSavedMsg`).

Two tiers of messages:

- **Cross-view** live in `messages.go` (`backToDashboardMsg`,
  `backFromImportMsg`, `openModalMsg`, `contentSizeMsg`, `openFoodFormMsg`,
  `openImportRequestedMsg`, `importedFoodMsg`, …). These cross the App boundary.
- **View-local** live in the view's own file (`foodsLoadedMsg` in `food.go`,
  `entriesLoadedMsg`/`dateChangedMsg` in `dashboard.go`).
  `foodSavedMsg` (declared in `food_form.go`) and `entrySavedMsg` (declared in
  `add_entry.go`, also fired by `edit_entry.go`'s update) are consumed by `App`
  — it owns the modal/form lifecycle, so they straddle the line.

Convention: message types are **unexported structs**, named `<thing><verb>Msg`.

**Errors are surfaced by the view that owns the action** — there is no global
error/status bar (one was removed; it was set but never rendered). The foods
view reloads-and-shows on failure (`foodModel.loadErr`, rendered inline by
`frame`); the food form shows `saveErr` in place. If you add an async action,
give its error a home in the owning view the same way.

---

## Store interfaces

Views don't depend on the concrete `*db.Store`. Each view declares a **narrow
interface** naming only the queries it runs, right above its model:

- `foodModel` → `foodStore` (`ListFoods`, `DeleteFood`) in `food.go`
- `foodFormModel` → `foodWriter` (`InsertFood`, `UpdateFood`) in `food_form.go`

`App` holds the real `*db.Store` and hands it to each constructor; `*db.Store`
satisfies both because Go interfaces are structural. This is "accept interfaces,
return structs" — the *consumer* defines the seam, not the `db` package. The
payoff is that a view is structurally incapable of calling a query it has no
business calling, and each view is testable with a tiny fake. It only works
because no view owns another: the form is a peer of foods under `App`, so the
list never has to forward write methods it doesn't use.

---

## Layout & sizing

The body is a single bordered box (`bodyBorderStyle`, `Padding(0, 2)`). `App`
derives the usable inner area from the terminal size using the named constants
at the top of `app.go`:

- `sideInsetW` (6) — horizontal inset (2 border cols + 2×2 padding).
- `belowH` / `borderH` / `chromeH` — vertical rows consumed by the hint row,
  the box border, and the chrome+blank rows.
- `contentOriginX` / `contentOriginY` — screen-space origin of the view content,
  **derived** from the above so a view that places a real cursor (the foods
  search) tracks the layout instead of hardcoding coordinates.

On resize, `App` broadcasts a `contentSizeMsg{width, height}` carrying the inner
content area; views store it (`contentW`/`contentH`) and size their scroll
windows from it.

### Windowed lists are measured, not counted

The dashboard and foods lists scroll a window over their rows. `windowStart`
(`window.go`) tracks the top of the window; the *size* of the window is computed
by **rendering the fixed chrome with an empty data region and measuring its
height** (`frame(...)` + `windowSize()` in both `dashboard.go` and `food.go`),
then subtracting from `contentH`.

This is deliberate: the previous code used hand-counted constants
(`internalChrome = 16`, `reserved = 12`) that silently went stale whenever a row
was added to a view. Measuring makes drift impossible. If you change what a
view's `frame` renders, the window resizes itself — **don't reintroduce a
counted constant.**

---

## Styles

All Lip Gloss styles are package-level vars in `styles.go` — never inline in a
`View()`. The palette tokens at the top come from the design mockup
(`design/Boba TUI.html`). Two rules worth knowing:

- **Macro color identity** (`colorCalories`/`colorProtein`/`colorCarbs`/
  `colorFat`) is the single source of truth for "what color represents this
  macro." Use these, never the raw palette tokens, when a color stands in for a
  metric.
- Modal/overlay styles carry an explicit `Background(colorPanelBg)` on **every**
  segment, because they're composited over the view and need an opaque surface.

Numbers are stored and passed as `units.Tenths` (fixed-point integer tenths) to
avoid float drift; render with `.ToString()` / `.ToStringWithUnit(...)`.

---

## Deferred cleanups

Decisions made during cleanup to *not* change something, with the reasoning, so
the next person doesn't re-litigate them blind.

### Numeric input is implemented two ways — left as-is

Two implementations of "validated numeric text field":

- `food_form.go` uses `textinput.Model` (bubbles) for its 4 numeric fields, with
  `validateNumeric` and a revert-on-`Err` guard (`food_form.go`).
- `add_entry.go` / `edit_entry.go` hand-roll a `grams string` with a static
  reverse-video caret (`addCaret`) and a tentative-append validation loop.

These could unify onto a single `textinput`-based numeric field. The hand-rolled
path isn't even necessary — `textinput` defaults to a virtual cursor
(`useVirtualCursor: true`), so it renders its own caret inside a modal panel
without the real terminal cursor that `App` withholds while a modal is open.

**Left as-is** because the payoff (two ~10-line sites) doesn't justify
refactoring the deliberately-stable `food_form` field construction and changing
the modal caret from a static block to `textinput`'s blinking virtual cursor (a
visible behavior change). Revisit if a third numeric input appears, or if the
grams modals ever need real cursor movement / mid-string editing.

### The OFF import list doesn't window — left as-is (stub)

`dashboard` and `foods` window their lists to the visible height. `import_off.go`
doesn't: it renders all results with hardcoded column widths and ignores
`contentSizeMsg`. Fine today because the results are a fixed 7-row fixture
(`stubOFFResults`), but when a real openfoodfacts client lands the result list
will need the same `frame`/`windowSize` treatment as the other two views (and
should consume `contentSizeMsg` rather than its own size tracking, which was
removed as dead).

### Search filter is duplicated — left as-is (stub)

`foodModel.refresh` and `addEntryModal.refresh` are the same case-insensitive
substring-on-name filter + cursor reset, over different element types
(`food.Food` vs `pickMatch`). A generic
`filterByName[T](items, query, name func(T) string)` would collapse the
matching. **Left as-is** because `pickMatch` is stub scaffolding: when add-entry
is wired to real data it'll likely switch to `food.Food`-backed rows, at which
point both sites filter the same type and the helper becomes clearly worth
extracting. Revisit then.
