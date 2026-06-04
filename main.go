package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "charm.land/bubbletea/v2"
	"github.com/rafael-takahashi/boba/api"
	"github.com/rafael-takahashi/boba/config"
	"github.com/rafael-takahashi/boba/db"
	"github.com/rafael-takahashi/boba/tui"
)

// version is stamped at build time by GoReleaser via -ldflags -X main.version=...
var version = "dev"

func main() {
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

	source := api.NewFDCClient(cfg.FdcApiKey)

	if _, err := tea.NewProgram(tui.NewApp(store, dbPath, version, cfg.Targets(), source)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "boba:", err)
		os.Exit(1)
	}
}
