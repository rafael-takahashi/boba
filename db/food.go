package db

import (
	"context"
	"fmt"

	"github.com/rafael-takahashi/boba/db/sqlc"
	"github.com/rafael-takahashi/boba/domain"
	"github.com/rafael-takahashi/boba/units"
)

func foodToDomain(r sqlc.Food) domain.Food {
	return domain.Food{
		ID:       r.ID,
		Name:     r.Name,
		Calories: units.Tenths(r.Calories),
		Protein:  units.Tenths(r.Protein),
		Carbs:    units.Tenths(r.Carbs),
		Fat:      units.Tenths(r.Fat),
	}
}

func (s *Store) ListFoods(ctx context.Context) ([]domain.Food, error) {
	rows, err := s.q.ListFoods(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing foods: %w", err)
	}
	out := make([]domain.Food, len(rows))
	for i, r := range rows {
		out[i] = foodToDomain(r)
	}
	return out, nil
}

func (s *Store) GetFood(ctx context.Context, id int64) (domain.Food, error) {
	r, err := s.q.GetFood(ctx, id)
	if err != nil {
		return domain.Food{}, fmt.Errorf("getting food %d: %w", id, err)
	}
	return foodToDomain(r), nil
}

func (s *Store) SearchFoods(ctx context.Context, query string) ([]domain.Food, error) {
	rows, err := s.q.SearchFoods(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("searching foods: %w", err)
	}
	out := make([]domain.Food, len(rows))
	for i, r := range rows {
		out[i] = foodToDomain(r)
	}
	return out, nil
}

func (s *Store) InsertFood(ctx context.Context, f domain.Food) error {
	if err := s.q.InsertFood(ctx, sqlc.InsertFoodParams{
		Name:     f.Name,
		Calories: int64(f.Calories),
		Protein:  int64(f.Protein),
		Carbs:    int64(f.Carbs),
		Fat:      int64(f.Fat),
	}); err != nil {
		return fmt.Errorf("inserting food: %w", err)
	}
	return nil
}

func (s *Store) UpdateFood(ctx context.Context, id int64, f domain.Food) error {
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
