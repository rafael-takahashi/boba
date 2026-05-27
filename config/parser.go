package config

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/rafael-takahashi/boba/units"
)

func parse(r io.Reader) (Config, error) {
	var cfg Config
	seen := map[string]bool{}
	s := bufio.NewScanner(r)

	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			return Config{}, fmt.Errorf("bad line: %q", line)
		}
		key = strings.TrimSpace(key)
		n, err := units.ParseTenths(strings.TrimSpace(val))
		if err != nil {
			return Config{}, fmt.Errorf("bad value for %s: %w", key, err)
		}
		switch key {
		case "calories":
			cfg.Calories = n
		case "protein":
			cfg.Protein = n
		case "carbs":
			cfg.Carbs = n
		case "fat":
			cfg.Fat = n
		default:
			return Config{}, fmt.Errorf("unknown key: %q", key)
		}
		seen[key] = true
	}
	if err := s.Err(); err != nil {
		return Config{}, fmt.Errorf("reading config: %w", err)
	}

	for _, k := range []string{"calories", "protein", "carbs", "fat"} {
		if !seen[k] {
			return Config{}, fmt.Errorf("missing key: %s", k)
		}
	}

	return cfg, nil
}
