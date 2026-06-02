package db

import (
	"context"
	"fmt"
	"time"

	"github.com/rafael-takahashi/boba/db/sqlc"
	"github.com/rafael-takahashi/boba/domain"
	"github.com/rafael-takahashi/boba/units"
)

func entryToDomain(id,
	foodID int64,
	name string,
	calories,
	protein,
	carbs,
	fat,
	grams int64,
	createdAt time.Time,
) domain.Entry {
	food := domain.Food{
		ID:       foodID,
		Name:     name,
		Calories: units.Tenths(calories),
		Protein:  units.Tenths(protein),
		Carbs:    units.Tenths(carbs),
		Fat:      units.Tenths(fat),
	}
	return domain.NewEntry(id, food, units.Tenths(grams), createdAt)
}

func (s *Store) ListEntries(
	ctx context.Context, from, to time.Time,
) ([]domain.Entry, error) {
	rows, err := s.q.ListEntries(ctx, sqlc.ListEntriesParams{
		CreatedAt:   from,
		CreatedAt_2: to,
	})
	if err != nil {
		return nil, fmt.Errorf("listing entries: %w", err)
	}
	out := make([]domain.Entry, len(rows))
	for i, r := range rows {
		out[i] = entryToDomain(
			r.ID, r.FoodID, r.Name, r.Calories, r.Protein, r.Carbs, r.Fat, r.Grams, r.CreatedAt)
	}
	return out, nil
}

func (s *Store) GetEntry(ctx context.Context, id int64) (domain.Entry, error) {
	r, err := s.q.GetEntry(ctx, id)
	if err != nil {
		return domain.Entry{}, fmt.Errorf("getting entry %d: %w", id, err)
	}
	entry := entryToDomain(
		r.ID, r.FoodID, r.Name, r.Calories, r.Protein, r.Carbs, r.Fat, r.Grams, r.CreatedAt)
	return entry, nil
}

func (s *Store) InsertEntry(ctx context.Context, foodID int64, grams units.Tenths) error {
	if err := s.q.InsertEntry(ctx, sqlc.InsertEntryParams{
		FoodID: foodID,
		Grams:  int64(grams),
	}); err != nil {
		return fmt.Errorf("inserting entry: %w", err)
	}
	return nil
}

func (s *Store) UpdateEntry(ctx context.Context, id int64, grams units.Tenths) error {
	if err := s.q.UpdateEntry(ctx, sqlc.UpdateEntryParams{
		ID:    id,
		Grams: int64(grams),
	}); err != nil {
		return fmt.Errorf("updating entry %d: %w", id, err)
	}
	return nil
}

func (s *Store) DeleteEntry(ctx context.Context, id int64) error {
	if err := s.q.DeleteEntry(ctx, id); err != nil {
		return fmt.Errorf("deleting entry %d: %w", id, err)
	}
	return nil
}
