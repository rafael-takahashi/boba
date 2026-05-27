# Design — Boba TUI

The authoritative visual design lives in **`Boba TUI.html`** next to this file. It is a Claude Design handoff bundle (HTML/CSS prototype) covering seven screens. Read it top to bottom before making styling decisions — the HTML is the source of truth, this README is just a quick map.

## How to read the prototype

`Boba TUI.html` is a single self-contained file. Open it in a browser to see the rendered design, or read it as text — the layout is mostly ASCII inside `<span>` tags with CSS color classes, so the structure is legible without rendering. The CSS variables at the top of the `<style>` block define every color token; the body has one `<section class="window">` block per screen, each preceded by an HTML comment `<!-- SCREEN N — TITLE -->`.

## Where it came from

Source URL (returns a gzipped tar of the bundle — `gunzip | tar -x`):

```
https://api.anthropic.com/v1/design/h/RiuIdLJiDPaigiY8i4XopA?open_file=Boba+TUI.html
```

The committed HTML is the canonical copy. Only re-fetch if Rafael shares a new URL.

Earlier bundle (3 screens, superseded): `https://api.anthropic.com/v1/design/h/az2XnFH2VI7v4rGJhijGpA?open_file=Boba+TUI.html`.

## Palette (from `:root` in the prototype)

Use these as the Lip Gloss color tokens.

| Token       | Value                          | Used for                                 |
|-------------|--------------------------------|------------------------------------------|
| `term-bg`   | `#19150f`                      | Terminal background (warm near-black)    |
| `fg`        | `oklch(0.94 0.018 85)`         | Primary text                             |
| `fg-dim`    | `oklch(0.74 0.015 80)`         | Secondary text                           |
| `fg-mute`   | `oklch(0.52 0.012 75)`         | Tertiary text                            |
| `fg-faint`  | `oklch(0.38 0.010 70)`         | Quaternary text (separators, hints)      |
| `border`    | `oklch(0.35 0.012 70)`         | Box-drawing chars                        |
| `amber`     | `oklch(0.80 0.13 72)`          | Main accent · calories bar · selected hint · `a` hotkey |
| `amber-2`   | `oklch(0.70 0.13 60)`          | Protein bar                              |
| `amber-3`   | `oklch(0.58 0.12 50)`          | Carbs bar                                |
| `sage`      | `oklch(0.75 0.06 145)`         | Fat bar · accent dots                    |
| `cream`     | `oklch(0.92 0.045 85)`         | Selected-row text · key labels · emphasized values |
| `red`       | `oklch(0.68 0.13 25)`          | Errors (reserved — not yet used)         |
| `selbg`     | `#2b2217`                      | Selected row background                  |

Selected rows also get a 2-char left border in `amber`.

Font: JetBrains Mono. That's a terminal-side concern, but mockups assume it.

## Screens

### 01 — Dashboard

Header: `┌─ boba · (•) (•) · track fast. eat well. ──── Mon 25 May 2026 ─┐`. Brand glyph is two bubble-pearl dots in cream.

Body sections:
- **today's macros** — four bars (calories/protein/carbs/fat), each with `current / target` and `%`. Each bar in its own color shade (amber → amber-2 → amber-3 → sage).
- **entries** — table with columns: time, food name + grams, kcal, protein, carbs, fat. Selected row highlighted with `selbg` + amber left border + `▸` cursor in amber. A faint separator line, then a `total` row in bold amber.
- **remaining today** — single summary line.

Footer hint row (outside the box): `[a] add  [d] delete  [e] edit  [f] foods  [j][k] move  [?] help  [q] quit`. `a` is amber-keyed; rest are cream-keyed.

Status bar: mode chip `NORMAL` (amber bg) · `today · 25 may` · `4 entries` · `1,420 kcal logged` · DB path · version.

### 02 — Quick-Add Entry (overlay)

The dashboard is dimmed (`opacity 0.32; saturate 0.6`) behind a centered overlay panel.

Panel content:
- Breadcrumb: `add entry › food › rice|` (cursor is a blinking amber block).
- Match box `┌─ 3 matches ───┐` listing fuzzy matches. First row selected.
- `selected:` line below the box with the picked food's per-100g macros.
- Hints: `[↑↓] select  [⏎] pick  [tab] grams  [esc] cancel`. `⏎` is amber-keyed.

Status bar mode chip is `INSERT` (cream bg, not amber).

### 03 — Foods (food database)

Header: `┌─ Foods · local library ──── 147 items ─┐`.

Body:
- Search line: `Search: / chicken|` with a right-aligned `filtered · 4 / 147` count.
- Table: Name, kcal/100g, Protein, Carbs, Fat, **tags** (e.g. `lean · meat`, `legume · veg`). Selected row in `cream`; rows above the separator are matches, rows below are faint non-matches still listed for context. Tags use `sage` for the selected row, `dim` otherwise.
- A `preview` pane below the list shows the selected food's full detail: name, created date, edit count, per-100g macro mini-bars.

Footer: `[a] add  [e] edit  [d] delete  [/] search  [s] sort  [esc] back`.

Status bar: mode chip `FOODS` · `147 items` · `filter: chicken → 4` · `sort: name ↑` · `last sync: just now` · version.

### 04 — Add Food

Pressing `a` from Foods. Form-style screen (`foods › new`) for creating a new local DB entry. Fields and validation states drawn in the HTML — read it when implementing the Add/Edit form task.

### 05 — Edit Food

Pressing `e` on a row. Same form as Add Food, pre-filled, with delta indicators against the original values. Breadcrumb is `foods › Chicken breast › edit`.

### 06 — Delete Confirm (overlay)

Pressing `d` on a row. Modal overlay over a dimmed Foods view; yes/no confirm.

### 07 — Import from Open Food Facts

OFF search + import flow. Reference for the M6 OFF integration.

## What the design adds beyond `spec.md`

These exist in the prototype but not in the written spec — flag with Rafael when implementing:

- Vim-style **status bar** at the bottom (mode chip, contextual info, DB path, version).
- **Time** column on entries (`07:42`, `12:15`).
- **Tags** column on foods (`lean · meat`).
- **Preview pane** in Foods (selected food's details under the list).
- **Sort key** `s` in Foods.
- **remaining today** summary line on the dashboard.
- Brand glyph `(•) (•)` and tagline `track fast. eat well.`.
- `/` to enter search in Foods.
- Quick-Add is an **overlay with dimmed dashboard behind**, not an inline takeover.
- Each macro bar uses a **different shade** (calories=amber, protein=amber-2, carbs=amber-3, fat=sage).

## What `spec.md` covers but the design does not yet show

Not in the prototype — design these from scratch or ask Rafael for an updated bundle:

- Quick-Add **step 2** (grams entry).
- **Help (`?`)** overlay.
- **Date navigation** (`t` to jump dates).
- **Error status line**.

## When design and spec disagree

The design adds polish the spec doesn't mention, and the spec covers states the design doesn't show. They don't fully agree. When in doubt, ask Rafael which takes precedence for the specific decision.
