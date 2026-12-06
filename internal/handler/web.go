package handler

import (
	"net/http"
	"strconv"

	"github.com/irfanekon/snippy/internal/model"
	"github.com/irfanekon/snippy/internal/service"
	"github.com/irfanekon/snippy/pkg/config"
	"github.com/irfanekon/snippy/web/templates"
)

type WebHandler struct {
	service *service.PasteService
	cfg     *config.Config
}

func NewWebHandler(s *service.PasteService) *WebHandler {
	return &WebHandler{service: s}
}

func (h *WebHandler) SetConfig(cfg *config.Config) {
	h.cfg = cfg
}

func (h *WebHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /", h.home)
	mux.HandleFunc("POST /paste", h.createPasteWeb)
}

func (h *WebHandler) home(w http.ResponseWriter, r *http.Request) {
	templates.Home().Render(r.Context(), w)
}

func (h *WebHandler) createPasteWeb(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		templates.Error("Invalid form data").Render(r.Context(), w)
		return
	}

	content := r.FormValue("content")
	if content == "" {
		templates.Error("Content is required").Render(r.Context(), w)
		return
	}

	if int64(len(content)) > h.cfg.MaxPasteSize {
		templates.Error("Content too large").Render(r.Context(), w)
		return
	}

	req := &model.CreatePasteRequest{
		Content:       content,
		Language:      r.FormValue("language"),
		BurnAfterRead: r.FormValue("burn_after_read") == "true",
	}

	ttlStr := r.FormValue("ttl_seconds")
	if ttlStr != "" {
		ttl, err := strconv.Atoi(ttlStr)
		if err != nil {
			ttl = 0
		}
		req.TTLSeconds = ttl
	}

	resp, err := h.service.CreatePaste(r.Context(), req, h.cfg)
	if err != nil {
		templates.Error("Failed to create paste: "+err.Error()).Render(r.Context(), w)
		return
	}

	templates.PasteResult(*resp).Render(r.Context(), w)
}
