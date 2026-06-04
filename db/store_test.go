package db

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/rafael-takahashi/boba/domain"
	"github.com/rafael-takahashi/boba/units"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestFoodRoundTrip(t *testing.T) {
	tests := []struct {
		name string
		food domain.Food
	}{
		{"whole values", domain.Food{Name: "Rice", Calories: 1300, Protein: 25, Carbs: 280, Fat: 3}},
		{"fractional tenths", domain.Food{Name: "Egg", Calories: 1554, Protein: 126, Carbs: 11, Fat: 106}},
		{"zeros", domain.Food{Name: "Water", Calories: 0, Protein: 0, Carbs: 0, Fat: 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t)
			ctx := context.Background()

			if err := s.InsertFood(ctx, tt.food); err != nil {
				t.Fatalf("InsertFood: %v", err)
			}

			foods, err := s.ListFoods(ctx)
			if err != nil {
				t.Fatalf("ListFoods: %v", err)
			}
			if len(foods) != 1 {
				t.Fatalf("got %d foods, want 1", len(foods))
			}

			got := foods[0]
			want := tt.food
			want.ID = got.ID
			if got != want {
				t.Errorf("round trip = %+v, want %+v", got, want)
			}

			byID, err := s.GetFood(ctx, got.ID)
			if err != nil {
				t.Fatalf("GetFood: %v", err)
			}
			if byID != want {
				t.Errorf("GetFood = %+v, want %+v", byID, want)
			}
		})
	}
}

func TestEntryRoundTripDenormalizesFood(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	food := domain.Food{Name: "Egg", Calories: 1554, Protein: 126, Carbs: 11, Fat: 106}
	if err := s.InsertFood(ctx, food); err != nil {
		t.Fatalf("InsertFood: %v", err)
	}
	foods, err := s.ListFoods(ctx)
	if err != nil {
		t.Fatalf("ListFoods: %v", err)
	}
	foodID := foods[0].ID

	const grams units.Tenths = 555
	if err := s.InsertEntry(ctx, foodID, grams); err != nil {
		t.Fatalf("InsertEntry: %v", err)
	}

	from := time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local)
	to := time.Date(3000, 1, 1, 0, 0, 0, 0, time.Local)
	entries, err := s.ListEntries(ctx, from, to)
	if err != nil {
		t.Fatalf("ListEntries: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("got %d entries, want 1", len(entries))
	}

	e := entries[0]
	if e.Grams != grams {
		t.Errorf("Grams = %d, want %d", e.Grams, grams)
	}
	wantFood := food
	wantFood.ID = foodID
	if e.Food != wantFood {
		t.Errorf("joined food = %+v, want %+v", e.Food, wantFood)
	}
	if e.CreatedAt.IsZero() {
		t.Error("CreatedAt is zero; default did not populate")
	}
}

func TestUpdateEntryGrams(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	if err := s.InsertFood(ctx, domain.Food{Name: "Rice", Calories: 1300}); err != nil {
		t.Fatalf("InsertFood: %v", err)
	}
	foods, _ := s.ListFoods(ctx)
	if err := s.InsertEntry(ctx, foods[0].ID, 100); err != nil {
		t.Fatalf("InsertEntry: %v", err)
	}

	from := time.Date(2000, 1, 1, 0, 0, 0, 0, time.Local)
	to := time.Date(3000, 1, 1, 0, 0, 0, 0, time.Local)
	entries, _ := s.ListEntries(ctx, from, to)
	id := entries[0].ID

	if err := s.UpdateEntry(ctx, id, 2505); err != nil {
		t.Fatalf("UpdateEntry: %v", err)
	}
	got, err := s.GetEntry(ctx, id)
	if err != nil {
		t.Fatalf("GetEntry: %v", err)
	}
	if got.Grams != 2505 {
		t.Errorf("Grams after update = %d, want 2505", got.Grams)
	}
}

func TestDeleteFoodHidesFromList(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()

	if err := s.InsertFood(ctx, domain.Food{Name: "Rice"}); err != nil {
		t.Fatalf("InsertFood: %v", err)
	}
	foods, _ := s.ListFoods(ctx)
	id := foods[0].ID

	if err := s.DeleteFood(ctx, id); err != nil {
		t.Fatalf("DeleteFood: %v", err)
	}

	foods, err := s.ListFoods(ctx)
	if err != nil {
		t.Fatalf("ListFoods: %v", err)
	}
	if len(foods) != 0 {
		t.Errorf("got %d foods after delete, want 0", len(foods))
	}
}
