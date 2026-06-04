package tui

import (
	"testing"
	"time"

	"github.com/rafael-takahashi/boba/domain"
	"github.com/rafael-takahashi/boba/units"
)

func entry(cal, protein, carbs, fat, grams units.Tenths) domain.Entry {
	food := domain.Food{Calories: cal, Protein: protein, Carbs: carbs, Fat: fat}
	return domain.NewEntry(0, food, grams, time.Time{})
}

func TestEntryTotals(t *testing.T) {
	tests := []struct {
		name string
		in   domain.Entry
		want macroTotals
	}{
		{
			name: "exact 100g",
			in:   entry(1554, 1260, 110, 1060, 1000),
			want: macroTotals{1554, 1260, 110, 1060},
		},
		{
			name: "half portion",
			in:   entry(1554, 1260, 110, 1060, 500),
			want: macroTotals{777, 630, 55, 530},
		},
		{
			name: "truncates toward zero",
			in:   entry(1554, 1260, 110, 1060, 555),
			want: macroTotals{862, 699, 61, 588},
		},
		{
			name: "tiny amount truncates to zero",
			in:   entry(1, 1, 1, 1, 10),
			want: macroTotals{0, 0, 0, 0},
		},
		{
			name: "zero grams",
			in:   entry(1554, 1260, 110, 1060, 0),
			want: macroTotals{0, 0, 0, 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := entryTotals(tt.in); got != tt.want {
				t.Errorf("entryTotals() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestTotalsSumsEntries(t *testing.T) {
	m := dashboardModel{entries: []domain.Entry{
		entry(1554, 1260, 110, 1060, 555),
		entry(1000, 500, 2000, 100, 1000),
	}}
	want := macroTotals{1862, 1199, 2061, 688}
	if got := m.totals(); got != want {
		t.Errorf("totals() = %+v, want %+v", got, want)
	}
}

func TestTotalsEmpty(t *testing.T) {
	var m dashboardModel
	if got := m.totals(); got != (macroTotals{}) {
		t.Errorf("totals() on empty = %+v, want zero", got)
	}
}
