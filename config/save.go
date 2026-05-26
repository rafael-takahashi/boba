package config

import (
	"fmt"
	"os"
	"path/filepath"
)

func Save(cfg Config) error {
	p, err := path()
	if err != nil {
		return err
	}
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
