# Food Import — Implementation Plan

> Lazy-load food data into the `foods` table from an external source, triggered
> by text search. Reduces the friction of manual entry.

## Decisions (the "why", so future-me doesn't relitigate)

- **Source: USDA FoodData Central (FDC), `Foundation` data type** (optionally
  `SR Legacy` too). Chosen over Open Food Facts because the real use case is
  *generic whole foods* searched by text. FDC Foundation is curated, clean, and
  has a real search ranking. OFF is barcode-first and its text search is noisy.
- **OFF is deferred, not rejected.** It stays viable behind the same interface
  for the packaged/branded case. We just don't build it now.
- **Interaction: picker list.** User types a query → list of candidates →
  selects one → it's inserted into `foods`. No auto-resolve. The human eyeballs
  the candidates, which is what makes any noisy source survivable.
- **Import is a _copy_, not a _reference_.** Like pasting a Google result, not
  syncing a record. Once imported, a food is indistinguishable from a
  hand-typed one and equally editable. **No source / source-id columns on
  `foods`.** No dedupe, no provenance, no re-verification — same semantics as
  manual entry (type "oat milk" twice → two rows, and that's fine).
- **Result shape is driven by the destination, not the source.** The `foods`
  table needs `name + calories + protein + carbs + fat`. So that's all a search
  result carries. Anything a source knows beyond that (brand, Nutri-Score,
  barcode) has nowhere to land and is dropped.

## The seam

A tiny interface in the (currently empty) `api/` package. Keep it minimal — a
single implementation is a guess, so don't add speculative methods for OFF yet.

```go
// api/source.go
type SearchResult struct {
  Name     string
  Calories units.Tenths // per 100g, tenths-kcal
  Protein  units.Tenths // per 100g, tenths-g
  Carbs    units.Tenths
  Fat      units.Tenths
}

type FoodSource interface {
  Search(ctx context.Context, query string) ([]SearchResult, error)
}
```

`SearchResult` maps 1:1 onto `domain.Food` (minus name→Name). It deliberately
omits brand/nutri/barcode.

## Reconciling with the existing scaffold

`tui/import_off.go` already exists and is **OFF-shaped**: brand / nutri /
barcode columns, `stubOFFResults()` fixtures, an `offResult` struct, an
`openfoodfacts.org` chrome header, and a barcode input field. It feeds
`domain.Food` via `offResult.toFood()` and emits `importedFoodMsg` /
`backFromImportMsg` (wired in `tui/app.go`).

This view needs to become source-agnostic and USDA-flavored:

- Drop the **brand**, **nutri**, and **code** columns from the table and
  preview — they don't exist in `SearchResult`. Show name + macros only.
- Drop the **barcode input** field (USDA Foundation has no barcodes). Leaves a
  single search input — simplifies focus handling (`cycleFocus`, the
  `offFieldSearch`/`offFieldBarcode` consts).
- Replace `offResult` with `api.SearchResult`; replace `toFood()` accordingly.
- Update the chrome header (`openfoodfacts.org` → `fooddata.usda.gov` or
  similar) and the "● online · 3.4M products" line.
- Consider renaming the file/model (`import_off.go` → `import.go`,
  `importOFFModel` → `importModel`) since it's no longer OFF-specific. Low
  priority, but the name will lie otherwise.

The messages (`importedFoodMsg`, `backFromImportMsg`, `openImportRequestedMsg`)
and the app wiring stay as-is — they already speak `domain.Food`.

## Implementation steps

1. **`api/` client.** Add the FDC client behind `FoodSource`.
   - Endpoint: `POST https://api.nal.usda.gov/fdc/v1/foods/search` (or GET with
     query params). Filter `dataType=["Foundation","SR Legacy"]`.
   - Needs an **API key** (`api.data.gov`, free). Read from config/env — see
     how `config/` already loads settings. Don't hardcode.
   - **Nutrient decoding is the fiddly part.** Macros come back as a
     `foodNutrients` array of objects keyed by nutrient *number*, not as named
     fields. Map by number:
     - `1008` Energy (kcal)
     - `1003` Protein
     - `1004` Total fat
     - `1005` Carbohydrate
     - Values are per 100g already. Multiply by 10 into `units.Tenths`
       (per the integer-tenths storage convention). Beware: some foods report
       energy in kJ (`1062`) instead of/in addition to kcal — prefer `1008`.
   - Wrap errors with context (`fmt.Errorf("searching FDC: %w", err)`).

2. **Wire search as a `tea.Cmd`.** Right now the view searches synchronously
   over a stub. Real network calls must not block `Update`:
   - On query submit (debounced, or on Enter), fire a `tea.Cmd` that calls
     `source.Search(ctx, query)` and returns a `searchResultsMsg{[]SearchResult}`
     or `errMsg`.
   - Handle the in-flight / empty / error states in `View`.

3. **Adapt the import view** per the reconciliation list above.

4. **Insert on select.** Selecting a row already emits `importedFoodMsg{food}`.
   Confirm that path lands in `InsertFood` (the food_form / app flow) so the
   copied food becomes a normal editable row.

## Deferred / out of scope

- OFF source implementation (second `FoodSource`).
- Barcode lookup (would reintroduce the barcode input; only meaningful for OFF
  or FDC Branded).
- Dedupe / provenance / re-verification (deliberately excluded — import is a
  copy).
- Disambiguation in the picker when names collide. A non-issue for Foundation;
  revisit only if/when OFF lands and the list gets ambiguous. It's a
  display-layer concern, not a contract change.
