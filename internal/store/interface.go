package store

import (
	"context"

	"github.com/irfanekon/snippy/internal/model"
)

type PasteStoreInterface interface {
	Create(ctx context.Context, paste *model.Paste) error
	Get(ctx context.Context, id string) (*model.Paste, error)
	IncrementViewCount(ctx context.Context, id string) error
	Delete(ctx context.Context, id string) error
	CleanupExpired(ctx context.Context) (int64, error)
}

var _ PasteStoreInterface = (*PasteStore)(nil)
var _ PasteStoreInterface = (*CachedPasteStore)(nil)
