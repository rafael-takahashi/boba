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

### Download a prebuilt binary (no Go required)

Grab the archive for your OS/arch from the
[latest release](https://github.com/rafael-takahashi/boba/releases/latest),
extract it, and put the binary somewhere on your `$PATH`:

```bash
tar -xzf boba_Darwin_arm64.tar.gz   # pick the archive that matches your machine
mkdir -p ~/.local/bin
mv boba ~/.local/bin/
boba
```

Ensure `~/.local/bin` is in your `$PATH`:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

> **macOS:** the first launch of a downloaded binary may be blocked by Gatekeeper.
> Either right-click the binary → **Open**, or run
> `xattr -d com.apple.quarantine ~/.local/bin/boba`.

### Via `go install`

If you have [Go](https://go.dev/dl/) 1.26 or newer:

```bash
go install github.com/rafael-takahashi/boba@latest
```

The binary lands in `$(go env GOPATH)/bin` — make sure that's on your `$PATH`.

### Build from source

```bash
git clone https://github.com/rafael-takahashi/boba.git
cd boba
go build -o boba .
```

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

---
