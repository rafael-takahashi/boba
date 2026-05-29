package domain

import (
	"time"

	"github.com/rafael-takahashi/boba/units"
)

type Entry struct {
	ID        int64
	food      Food
	grams     units.Tenths
	createdAt time.Time
}

func NewEntry(id int64, food Food, grams units.Tenths, createdAt time.Time) Entry {
	return Entry{
		ID:        id,
		food:      food,
		grams:     grams,
		createdAt: createdAt,
	}
}
