# Boba

A lightweight terminal-based calorie and macro tracker. Log what you eat, keep a reusable food database, and watch your daily totals against your targets — all from your terminal.

**Version:** 1.0.0

---

## Features

- Daily entry tracking: add, edit, and delete food entries by gram weight
- Live dashboard with calorie and macro (protein / carbs / fat) bars against your targets
- Navigate day by day, or jump back to today
- Reusable food database: add, edit, and delete foods
- Import foods from the USDA [FoodData Central](https://fdc.nal.usda.gov/) database
- Local SQLite storage, configurable macro targets
- Fully keyboard-driven interface

### Screenshots

#### Dashboard
![Dashboard](assets/dashboard.png)

#### Food Database
![Food database](assets/foods.png)

#### Import from FoodData Central
![Import view](assets/import.png)

---

## Installation

Requires [Go](https://go.dev/dl/) 1.26 or newer.

### Build from Source

```bash
git clone https://github.com/rafael-takahashi/boba.git
cd boba
go build -o boba .
```

**Linux / macOS**

```bash
mkdir -p ~/.local/bin
cp boba ~/.local/bin/
chmod +x ~/.local/bin/boba
boba
```

Ensure `~/.local/bin` is in your `$PATH`:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

### Via `go install`

```bash
go install github.com/rafael-takahashi/boba@latest
```

The binary lands in `$(go env GOPATH)/bin` — make sure that's on your `$PATH`.

---

## Usage

Run `boba` to open the dashboard. Press `?` in any view for a context-specific key reference.

### Dashboard

| Key     | Action            |
|---------|-------------------|
| `a`     | Add an entry      |
| `e`     | Edit entry        |
| `d`     | Delete entry      |
| `f`     | Open food database |
| `↑` `↓` | Move selection    |
| `←` `→` | Change day        |
| `t`     | Return to today   |
| `?`     | Help              |
| `ctrl+c`| Quit              |

### Foods

| Key      | Action                          |
|----------|---------------------------------|
| `ctrl+a` | Add a food                      |
| `ctrl+e` | Edit food                       |
| `ctrl+d` | Delete food                     |
| `ctrl+q` | Import from FoodData Central    |
| `↑` `↓`  | Move selection                  |
| `esc`    | Back to dashboard               |

---

## Configuration

Config and data files are created automatically on first run.

| File     | Location                            |
|----------|-------------------------------------|
| Database | `~/.local/share/boba/boba.db`       |
| Config   | `~/.config/boba/config.ini`         |

### config.ini

Macro targets are stored in real units (grams, kcal). The defaults:

```ini
calories = 2200
protein = 120
carbs = 270
fat = 70
fdc_api_key =
```

To import foods from FoodData Central, request a free API key at
[fdc.nal.usda.gov/api-key-signup](https://fdc.nal.usda.gov/api-key-signup.html)
and set `fdc_api_key` in your config.
