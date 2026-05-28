package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "charm.land/bubbletea/v2"
	"github.com/rafael-takahashi/boba/config"
	"github.com/rafael-takahashi/boba/db"
	"github.com/rafael-takahashi/boba/tui"
)

func main() {
	const version = "0.1.0"
	home, _ := os.UserHomeDir()
	dbPath := filepath.Join(home, ".local/share/boba/boba.db")
	os.MkdirAll(filepath.Dir(dbPath), 0o755)

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "boba:", err)
		os.Exit(1)
	}

	store, err := db.Open(dbPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "boba:", err)
		os.Exit(1)
	}
	defer store.Close()

	// Tell the terminal: your default background is now #19150f. Unpainted
	// cells inherit this, so the rendered UI looks like a solid theme rather
	// than the user's wallpaper bleeding through transparent cells.
	// OSC 111 on exit restores the user's original background.
	fmt.Print("\x1b]11;#19150f\x1b\\")
	defer fmt.Print("\x1b]111\x1b\\")

	if _, err := tea.NewProgram(tui.NewApp(store, dbPath, version, cfg.Targets())).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "boba:", err)
		os.Exit(1)
	}
}
