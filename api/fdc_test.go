package api

import (
	"testing"

	"github.com/rafael-takahashi/boba/domain"
	"github.com/rafael-takahashi/boba/units"
)

func food(nutrients ...struct {
	num nutrient
	val float64
}) fdcFood {
	f := fdcFood{Description: "Test Food"}
	for _, n := range nutrients {
		f.FoodNutrients = append(f.FoodNutrients, struct {
			NutrientNumber nutrient `json:"nutrientNumber"`
			Value          float64  `json:"value"`
		}{NutrientNumber: n.num, Value: n.val})
	}
	return f
}

type nut = struct {
	num nutrient
	val float64
}

func TestToDomain(t *testing.T) {
	tests := []struct {
		name string
		in   fdcFood
		want domain.Food
	}{
		{
			name: "all nutrients, specific energy preferred over general",
			in: food(
				nut{Protein, 12.6}, nut{Fat, 10.6}, nut{Carbs, 1.1},
				nut{EnergyGeneral, 160}, nut{EnergySpecific, 155.4},
			),
			want: domain.Food{Name: "Test Food", Protein: 126, Fat: 106, Carbs: 11, Calories: 1554},
		},
		{
			name: "falls back to general energy when specific absent",
			in:   food(nut{Protein, 12.6}, nut{EnergyGeneral, 160}),
			want: domain.Food{Name: "Test Food", Protein: 126, Calories: 1600},
		},
		{
			name: "zero specific energy falls back to general",
			in:   food(nut{EnergySpecific, 0}, nut{EnergyGeneral, 160}),
			want: domain.Food{Name: "Test Food", Calories: 1600},
		},
		{
			name: "no energy nutrient leaves calories zero",
			in:   food(nut{Protein, 12.6}),
			want: domain.Food{Name: "Test Food", Protein: 126},
		},
		{
			name: "negative values clamped to zero",
			in:   food(nut{Protein, -5}, nut{Fat, -0.1}, nut{EnergySpecific, -100}),
			want: domain.Food{Name: "Test Food"},
		},
		{
			name: "missing nutrients default to zero",
			in:   food(),
			want: domain.Food{Name: "Test Food"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := toDomain(tt.in); got != tt.want {
				t.Errorf("toDomain() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestToDomainRounding(t *testing.T) {
	got := toDomain(food(nut{Protein, 12.34}))
	if got.Protein != units.Tenths(123) {
		t.Errorf("Protein = %d, want 123", got.Protein)
	}
}
