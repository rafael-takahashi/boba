package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func path() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("home dir: %w", err)
	}
	return filepath.Join(home, ".config", "boba", "config.toml"), nil
}

func Load() (Config, error) {
	p, err := path()
	if err != nil {
		return Config{}, err
	}

	f, err := os.Open(p)
	if errors.Is(err, fs.ErrNotExist) {
		return reset()
	}
	if err != nil {
		return Config{}, fmt.Errorf("opening %s: %w", p, err)
	}
	defer f.Close()

	cfg, err := parse(f)
	if err != nil {
		return Config{}, fmt.Errorf("parsing %s: %w", p, err)
	}
	return cfg, nil
}

func reset() (Config, error) {
	cfg := defaultConfig()
	if err := Save(cfg); err != nil {
		return cfg, fmt.Errorf("writing default config: %w", err)
	}
	return cfg, nil
}
