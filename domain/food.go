package domain

import (
	"github.com/rafael-takahashi/boba/units"
)

type Food struct {
	ID       int64
	Name     string
	Calories units.Tenths
	Protein  units.Tenths
	Carbs    units.Tenths
	Fat      units.Tenths
}
