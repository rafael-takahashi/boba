package api

import (
	"context"

	"github.com/rafael-takahashi/boba/domain"
)

type FoodSource interface {
	Search(ctx context.Context, query string) ([]domain.Food, error)
}
