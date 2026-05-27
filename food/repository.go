package food

import (
	"context"
)

type Repository interface {
	List(ctx context.Context) ([]Food, error)
	Get(ctx context.Context, id int64) (Food, error)
	Insert(ctx context.Context, f Food) (Food, error)
	Update(ctx context.Context, id int64, f Food) error
	Delete(ctx context.Context, id int64) error
}
