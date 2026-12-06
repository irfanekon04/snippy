package service

import (
	"context"
	"errors"
	"time"

	"github.com/irfanekon/snippy/internal/model"
	"github.com/irfanekon/snippy/internal/store"
	"github.com/irfanekon/snippy/pkg/config"
)

var (
	ErrPasteNotFound   = store.ErrPasteNotFound
	ErrPasteExpired    = store.ErrPasteExpired
	ErrContentTooLarge = errors.New("content exceeds maximum size")
)

type PasteService struct {
	store store.PasteStoreInterface
	cfg   *config.Config
}

func NewPasteService(s store.PasteStoreInterface) *PasteService {
	return &PasteService{store: s}
}

func (s *PasteService) CreatePaste(ctx context.Context, req *model.CreatePasteRequest, cfg *config.Config) (*model.PasteResponse, error) {
	if int64(len(req.Content)) > cfg.MaxPasteSize {
		return nil, ErrContentTooLarge
	}

	paste := &model.Paste{
		ID:            store.GenerateID(),
		Content:       req.Content,
		Language:      req.Language,
		BurnAfterRead: req.BurnAfterRead,
		ViewCount:     0,
		CreatedAt:     time.Now(),
	}

	if req.TTLSeconds > 0 {
		expiresAt := time.Now().Add(time.Duration(req.TTLSeconds) * time.Second)
		paste.ExpiresAt = &expiresAt
	}

	if err := s.store.Create(ctx, paste); err != nil {
		return nil, err
	}

	return &model.PasteResponse{
		ID:            paste.ID,
		URL:           cfg.BaseURL + "/p/" + paste.ID,
		ExpiresAt:     paste.ExpiresAt,
		BurnAfterRead: paste.BurnAfterRead,
	}, nil
}

func (s *PasteService) GetPaste(ctx context.Context, id string, cfg *config.Config) (*model.Paste, error) {
	paste, err := s.store.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	if paste.ExpiresAt != nil && paste.ExpiresAt.Before(time.Now()) {
		return nil, ErrPasteExpired
	}

	if err := s.store.IncrementViewCount(ctx, id); err != nil {
		return nil, err
	}

	if paste.BurnAfterRead {
		go func() {
			_ = s.store.Delete(context.Background(), id)
		}()
	}

	return paste, nil
}

func (s *PasteService) DeletePaste(ctx context.Context, id string) error {
	return s.store.Delete(ctx, id)
}

func (s *PasteService) CleanupExpired(ctx context.Context) (int64, error) {
	return s.store.CleanupExpired(ctx)
}
