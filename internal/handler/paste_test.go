package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/irfanekon/snippy/internal/model"
	"github.com/irfanekon/snippy/internal/service"
	"github.com/irfanekon/snippy/internal/store"
	"github.com/irfanekon/snippy/pkg/config"
)

func TestPasteHandler_CreatePaste(t *testing.T) {
	cfg := &config.Config{
		Port:         "8080",
		DatabaseURL:  "",
		MaxPasteSize: 1048576,
		BaseURL:      "http://localhost:8080",
	}

	mockStore := &MockPasteStore{}
	pasteService := service.NewPasteService(mockStore)
	pasteHandler := NewPasteHandler(pasteService)
	pasteHandler.SetConfig(cfg)

	reqBody := model.CreatePasteRequest{
		Content:       "test content",
		Language:      "go",
		TTLSeconds:    3600,
		BurnAfterRead: false,
	}

	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/pastes", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	pasteHandler.createPaste(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var resp model.PasteResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.ID == "" {
		t.Error("expected paste ID in response")
	}
}

func TestPasteHandler_CreatePaste_EmptyContent(t *testing.T) {
	cfg := &config.Config{
		Port:         "8080",
		MaxPasteSize: 1048576,
		BaseURL:      "http://localhost:8080",
	}

	mockStore := &MockPasteStore{}
	pasteService := service.NewPasteService(mockStore)
	pasteHandler := NewPasteHandler(pasteService)
	pasteHandler.SetConfig(cfg)

	reqBody := model.CreatePasteRequest{Content: ""}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/pastes", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	pasteHandler.createPaste(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestPasteHandler_CreatePaste_TooLarge(t *testing.T) {
	cfg := &config.Config{
		Port:         "8080",
		MaxPasteSize: 10,
		BaseURL:      "http://localhost:8080",
	}

	mockStore := &MockPasteStore{}
	pasteService := service.NewPasteService(mockStore)
	pasteHandler := NewPasteHandler(pasteService)
	pasteHandler.SetConfig(cfg)

	reqBody := model.CreatePasteRequest{Content: "this is way too long"}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/pastes", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	pasteHandler.createPaste(w, req)

	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("expected status %d, got %d", http.StatusRequestEntityTooLarge, w.Code)
	}
}

func TestPasteHandler_GetPaste(t *testing.T) {
	cfg := &config.Config{
		Port:         "8080",
		MaxPasteSize: 1048576,
		BaseURL:      "http://localhost:8080",
	}

	mockStore := &MockPasteStore{
		GetFunc: func(ctx context.Context, id string) (*model.Paste, error) {
			return &model.Paste{
				ID:        "test123",
				Content:   "test content",
				Language:  "go",
				ViewCount: 0,
				CreatedAt: time.Now(),
			}, nil
		},
		IncrementFunc: func(ctx context.Context, id string) error {
			return nil
		},
	}
	pasteService := service.NewPasteService(mockStore)
	pasteHandler := NewPasteHandler(pasteService)
	pasteHandler.SetConfig(cfg)

	mux := http.NewServeMux()
	pasteHandler.RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodGet, "/api/pastes/test123", nil)
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestRateLimiter(t *testing.T) {
	rl := NewRateLimiter(5, 10)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "127.0.0.1:12345"
	w := httptest.NewRecorder()

	handler := rl.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for i := 0; i < 10; i++ {
		handler.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("request %d: expected 200, got %d", i, w.Code)
		}
		w = httptest.NewRecorder()
	}

	handler.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Errorf("expected 429 after limit, got %d", w.Code)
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
