package config

import "github.com/rafael-takahashi/boba/units"

type Config struct {
	Calories int
	Protein  int
	Carbs    int
	Fat      int
}

func Defaults() Config {
	return Config{Calories: 2000, Protein: 150, Carbs: 250, Fat: 65}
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
