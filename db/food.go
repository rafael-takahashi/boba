package db

import (
	"context"
	"fmt"

	"github.com/rafael-takahashi/boba/db/sqlc"
	"github.com/rafael-takahashi/boba/food"
	"github.com/rafael-takahashi/boba/units"
)

func toDomain(r sqlc.Food) food.Food {
	return food.Food{
		ID:       r.ID,
		Name:     r.Name,
		Calories: units.Tenths(r.Calories),
		Protein:  units.Tenths(r.Protein),
		Carbs:    units.Tenths(r.Carbs),
		Fat:      units.Tenths(r.Fat),
	}
}

func (s *Store) ListFoods(ctx context.Context) ([]food.Food, error) {
	rows, err := s.q.ListFoods(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing foods: %w", err)
	}
	out := make([]food.Food, len(rows))
	for i, r := range rows {
		out[i] = toDomain(r)
	}
	return out, nil
}

func (s *Store) GetFood(ctx context.Context, id int64) (food.Food, error) {
	r, err := s.q.GetFood(ctx, id)
	if err != nil {
		return food.Food{}, fmt.Errorf("getting food %d: %w", id, err)
	}
	return toDomain(r), nil
}

func (s *Store) SearchFoods(ctx context.Context, query string) ([]food.Food, error) {
	rows, err := s.q.SearchFoods(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("searching foods: %w", err)
	}
	out := make([]food.Food, len(rows))
	for i, r := range rows {
		out[i] = toDomain(r)
	}
	return out, nil
}

func (s *Store) InsertFood(ctx context.Context, f food.Food) (food.Food, error) {
	r, err := s.q.InsertFood(ctx, sqlc.InsertFoodParams{
		Name:     f.Name,
		Calories: int64(f.Calories),
		Protein:  int64(f.Protein),
		Carbs:    int64(f.Carbs),
		Fat:      int64(f.Fat),
	})
	if err != nil {
		return food.Food{}, fmt.Errorf("inserting food: %w", err)
	}
	return toDomain(r), nil
}

func (s *Store) UpdateFood(ctx context.Context, id int64, f food.Food) error {
	if err := s.q.UpdateFood(ctx, sqlc.UpdateFoodParams{
		ID:       id,
		Name:     f.Name,
		Calories: int64(f.Calories),
		Protein:  int64(f.Protein),
		Carbs:    int64(f.Carbs),
		Fat:      int64(f.Fat),
	}); err != nil {
		return fmt.Errorf("updating food %d: %w", id, err)
	}
	return nil
}

func (s *Store) DeleteFood(ctx context.Context, id int64) error {
	if err := s.q.DeleteFood(ctx, id); err != nil {
		return fmt.Errorf("deleting food %d: %w", id, err)
	}
	return nil
}
