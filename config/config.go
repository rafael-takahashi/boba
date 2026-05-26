package config

import "github.com/rafael-takahashi/boba/units"

type Config struct {
	Calories int
	Protein  int
	Carbs    int
	Fat      int
}

func defaultConfig() Config {
	return Config{Calories: 2200, Protein: 120, Carbs: 270, Fat: 70}
}

type Targets struct {
	Calories, Protein, Carbs, Fat units.Tenths
}

func (c Config) Targets() Targets {
	return Targets{
		Calories: units.FromWhole(c.Calories),
		Protein:  units.FromWhole(c.Protein),
		Carbs:    units.FromWhole(c.Carbs),
		Fat:      units.FromWhole(c.Fat),
	}
}
