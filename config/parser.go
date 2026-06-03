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
		val = strings.TrimSpace(val)
		switch key {
		case "calories":
			n, err := units.ParseTenths(val)
			if err != nil {
				return Config{}, fmt.Errorf("bad value for %s: %w", key, err)
			}
			cfg.Calories = n
		case "protein":
			n, err := units.ParseTenths(val)
			if err != nil {
				return Config{}, fmt.Errorf("bad value for %s: %w", key, err)
			}
			cfg.Protein = n
		case "carbs":
			n, err := units.ParseTenths(val)
			if err != nil {
				return Config{}, fmt.Errorf("bad value for %s: %w", key, err)
			}
			cfg.Carbs = n
		case "fat":
			n, err := units.ParseTenths(val)
			if err != nil {
				return Config{}, fmt.Errorf("bad value for %s: %w", key, err)
			}
			cfg.Fat = n
		case "fdc_api_key":
			cfg.FdcApiKey = val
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
