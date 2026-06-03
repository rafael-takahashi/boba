package api

import (
	"context"
	"fmt"

	"github.com/rafael-takahashi/boba/domain"
)

type StatusError struct {
	Code int
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("FDC returned status %d", e.Code)
}

type FoodSource interface {
	Ping(ctx context.Context) error
	Search(ctx context.Context, query string) ([]domain.Food, error)
}
