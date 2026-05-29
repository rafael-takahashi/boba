package domain

import (
	"time"

	"github.com/rafael-takahashi/boba/units"
)

type Entry struct {
	ID        int64
	Food      Food
	Grams     units.Tenths
	CreatedAt time.Time
}

func NewEntry(id int64, food Food, grams units.Tenths, createdAt time.Time) Entry {
	return Entry{
		ID:        id,
		Food:      food,
		Grams:     grams,
		CreatedAt: createdAt,
	}
}
