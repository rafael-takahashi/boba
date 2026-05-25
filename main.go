package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/rafael-takahashi/boba/tui"
)

func main() {
	const version = "0.1.0"
	const dbPath = "~/.local/share/boba/boba.db"

	if _, err := tea.NewProgram(tui.NewApp(dbPath, version)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "boba:", err)
		os.Exit(1)
	}
}
