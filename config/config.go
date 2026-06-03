package config

import "github.com/rafael-takahashi/boba/units"

type Config struct {
	Calories  units.Tenths
	Protein   units.Tenths
	Carbs     units.Tenths
	Fat       units.Tenths
	FdcApiKey string
}

// Defaults are written in tenths (the storage unit), so 22000 == 2200 kcal.
func defaultConfig() Config {
	return Config{Calories: 22000, Protein: 1200, Carbs: 2700, Fat: 700}
}

type Targets struct {
	Calories, Protein, Carbs, Fat units.Tenths
}

func (c Config) Targets() Targets {
	return Targets{Calories: c.Calories, Protein: c.Protein, Carbs: c.Carbs, Fat: c.Fat}
}
