package service

import (
	"context"
	"testing"
	"time"

	"github.com/irfanekon/snippy/internal/model"
	"github.com/irfanekon/snippy/internal/store"
	"github.com/irfanekon/snippy/pkg/config"
)

func TestPasteService_CreatePaste(t *testing.T) {
	cfg := &config.Config{
		MaxPasteSize: 1048576,
		BaseURL:      "http://localhost:8080",
	}

	mockStore := &MockPasteStore{}
	pasteService := NewPasteService(mockStore)

	req := &model.CreatePasteRequest{
		Content:       "test content",
		Language:      "go",
		TTLSeconds:    3600,
		BurnAfterRead: false,
	}

	resp, err := pasteService.CreatePaste(context.Background(), req, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.ID == "" {
		t.Error("expected paste ID in response")
	}
	if resp.URL != "http://localhost:8080/p/"+resp.ID {
		t.Error("unexpected URL format")
	}
	if resp.ExpiresAt == nil {
		t.Error("expected expiration time")
	}
	if resp.BurnAfterRead != false {
		t.Error("expected burn after read to be false")
	}
}

func TestPasteService_CreatePaste_TooLarge(t *testing.T) {
	cfg := &config.Config{
		MaxPasteSize: 10,
		BaseURL:      "http://localhost:8080",
	}

	mockStore := &MockPasteStore{}
	pasteService := NewPasteService(mockStore)

	req := &model.CreatePasteRequest{Content: "this is way too long"}

	_, err := pasteService.CreatePaste(context.Background(), req, cfg)
	if err != ErrContentTooLarge {
		t.Errorf("expected ErrContentTooLarge, got %v", err)
	}
}

func TestPasteService_CreatePaste_NoTTL(t *testing.T) {
	cfg := &config.Config{
		MaxPasteSize: 1048576,
		BaseURL:      "http://localhost:8080",
	}

	mockStore := &MockPasteStore{}
	pasteService := NewPasteService(mockStore)

	req := &model.CreatePasteRequest{
		Content:       "test content",
		Language:      "go",
		TTLSeconds:    0,
		BurnAfterRead: false,
	}

	resp, err := pasteService.CreatePaste(context.Background(), req, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.ExpiresAt != nil {
		t.Error("expected no expiration when TTL is 0")
	}
}

func TestPasteService_GetPaste_NotFound(t *testing.T) {
	cfg := &config.Config{MaxPasteSize: 1048576, BaseURL: "http://localhost:8080"}

	mockStore := &MockPasteStore{
		GetFunc: func(ctx context.Context, id string) (*model.Paste, error) {
			return nil, store.ErrPasteNotFound
		},
	}
	pasteService := NewPasteService(mockStore)

	_, err := pasteService.GetPaste(context.Background(), "nonexistent", cfg)
	if err != ErrPasteNotFound {
		t.Errorf("expected ErrPasteNotFound, got %v", err)
	}
}

func TestPasteService_GetPaste_Expired(t *testing.T) {
	cfg := &config.Config{MaxPasteSize: 1048576, BaseURL: "http://localhost:8080"}

	expiredTime := time.Now().Add(-time.Hour)
	mockStore := &MockPasteStore{
		GetFunc: func(ctx context.Context, id string) (*model.Paste, error) {
			return &model.Paste{
				ID:        "test123",
				Content:   "test content",
				ExpiresAt: &expiredTime,
			}, nil
		},
	}
	pasteService := NewPasteService(mockStore)

	_, err := pasteService.GetPaste(context.Background(), "test123", cfg)
	if err != ErrPasteExpired {
		t.Errorf("expected ErrPasteExpired, got %v", err)
	}
}

func TestPasteService_GetPaste_BurnAfterRead(t *testing.T) {
	cfg := &config.Config{MaxPasteSize: 1048576, BaseURL: "http://localhost:8080"}

	deleteCalled := false
	mockStore := &MockPasteStore{
		GetFunc: func(ctx context.Context, id string) (*model.Paste, error) {
			return &model.Paste{
				ID:            "test123",
				Content:       "secret",
				BurnAfterRead: true,
				ViewCount:     0,
				CreatedAt:     time.Now(),
			}, nil
		},
		DeleteFunc: func(ctx context.Context, id string) error {
			deleteCalled = true
			return nil
		},
	}
	pasteService := NewPasteService(mockStore)

	_, err := pasteService.GetPaste(context.Background(), "test123", cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	time.Sleep(50 * time.Millisecond)

	if !deleteCalled {
		t.Error("expected Delete to be called for burn-after-read paste")
	}
}

type MockPasteStore struct {
	CreateFunc    func(ctx context.Context, paste *model.Paste) error
	GetFunc       func(ctx context.Context, id string) (*model.Paste, error)
	IncrementFunc func(ctx context.Context, id string) error
	DeleteFunc    func(ctx context.Context, id string) error
	CleanupFunc   func(ctx context.Context) (int64, error)
}

func (m *MockPasteStore) Create(ctx context.Context, paste *model.Paste) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, paste)
	}
	return nil
}

func (m *MockPasteStore) Get(ctx context.Context, id string) (*model.Paste, error) {
	if m.GetFunc != nil {
		return m.GetFunc(ctx, id)
	}
	return nil, store.ErrPasteNotFound
}

func (m *MockPasteStore) IncrementViewCount(ctx context.Context, id string) error {
	if m.IncrementFunc != nil {
		return m.IncrementFunc(ctx, id)
	}
	return nil
}

func (m *MockPasteStore) Delete(ctx context.Context, id string) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, id)
	}
	return nil
}

func (m *MockPasteStore) CleanupExpired(ctx context.Context) (int64, error) {
	if m.CleanupFunc != nil {
		return m.CleanupFunc(ctx)
	}
	return 0, nil
}
