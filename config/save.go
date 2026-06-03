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
		"calories = %s\nprotein = %s\ncarbs = %s\nfat = %s\n fdc_api_key = %s\n",
		cfg.Calories.ToString(), cfg.Protein.ToString(), cfg.Carbs.ToString(), cfg.Fat.ToString(), cfg.FdcApiKey,
	)
	return err
}
