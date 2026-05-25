package config

import (
	"fmt"
	"os"
	"path/filepath"
)

func Save(p string, cfg Config) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	f, err := os.Create(p)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f,
		"calories = %d\nprotein = %d\ncarbs = %d\nfat = %d\n",
		cfg.Calories, cfg.Protein, cfg.Carbs, cfg.Fat,
	)
	return err
}
