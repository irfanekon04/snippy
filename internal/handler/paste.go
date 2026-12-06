package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/irfanekon/snippy/internal/model"
	"github.com/irfanekon/snippy/internal/service"
	"github.com/irfanekon/snippy/pkg/config"
	"github.com/irfanekon/snippy/pkg/util"
)

type PasteHandler struct {
	service *service.PasteService
	cfg     *config.Config
}

func NewPasteHandler(s *service.PasteService) *PasteHandler {
	return &PasteHandler{service: s}
}

func (h *PasteHandler) SetConfig(cfg *config.Config) {
	h.cfg = cfg
}

func (h *PasteHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/pastes", h.createPaste)
	mux.HandleFunc("GET /p/{id}", h.getPasteHTML)
	mux.HandleFunc("GET /api/pastes/{id}", h.getPasteJSON)
	mux.HandleFunc("DELETE /api/pastes/{id}", h.deletePaste)
	mux.HandleFunc("GET /healthz", h.healthCheck)
}

func (h *PasteHandler) createPaste(w http.ResponseWriter, r *http.Request) {
	if r.ContentLength > h.cfg.MaxPasteSize {
		h.writeError(w, http.StatusRequestEntityTooLarge, "content too large")
		return
	}

	var req model.CreatePasteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if req.Content == "" {
		h.writeError(w, http.StatusBadRequest, "content is required")
		return
	}

	resp, err := h.service.CreatePaste(r.Context(), &req, h.cfg)
	if err != nil {
		switch err {
		case service.ErrContentTooLarge:
			h.writeError(w, http.StatusRequestEntityTooLarge, err.Error())
		default:
			h.writeError(w, http.StatusInternalServerError, "failed to create paste")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func (h *PasteHandler) getPasteHTML(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "id is required")
		return
	}

	paste, err := h.service.GetPaste(r.Context(), id, h.cfg)
	if err != nil {
		switch err {
		case service.ErrPasteNotFound:
			h.writeError(w, http.StatusNotFound, "paste not found")
		case service.ErrPasteExpired:
			h.writeError(w, http.StatusGone, "paste has expired")
		default:
			h.writeError(w, http.StatusInternalServerError, "failed to get paste")
		}
		return
	}

	raw := r.URL.Query().Get("raw") == "1"
	if raw {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(paste.Content))
		return
	}

	highlighted := util.HighlightCode(paste.Content, paste.Language)
	html := renderPasteHTML(paste, highlighted)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(html))
}

func (h *PasteHandler) getPasteJSON(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "id is required")
		return
	}

	paste, err := h.service.GetPaste(r.Context(), id, h.cfg)
	if err != nil {
		switch err {
		case service.ErrPasteNotFound:
			h.writeError(w, http.StatusNotFound, "paste not found")
		case service.ErrPasteExpired:
			h.writeError(w, http.StatusGone, "paste has expired")
		default:
			h.writeError(w, http.StatusInternalServerError, "failed to get paste")
		}
		return
	}

	resp := model.PasteResponse{
		ID:        paste.ID,
		URL:       h.cfg.BaseURL + "/p/" + paste.ID,
		ExpiresAt: paste.ExpiresAt,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *PasteHandler) deletePaste(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "id is required")
		return
	}

	if err := h.service.DeletePaste(r.Context(), id); err != nil {
		switch err {
		case service.ErrPasteNotFound:
			h.writeError(w, http.StatusNotFound, "paste not found")
		default:
			h.writeError(w, http.StatusInternalServerError, "failed to delete paste")
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *PasteHandler) healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (h *PasteHandler) writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func renderPasteHTML(paste *model.Paste, highlightedCode string) string {
	return `<!DOCTYPE html>
<html>
<head>
    <title>Snippy - ` + paste.ID + `</title>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <style>
        body { font-family: system-ui, sans-serif; max-width: 800px; margin: 2rem auto; padding: 0 1rem; }
        pre { background: #272822; color: #f8f8f2; padding: 1rem; border-radius: 8px; overflow-x: auto; }
        code { font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace; font-size: 0.9rem; line-height: 1.5; }
        .meta { color: #666; margin-bottom: 1rem; font-size: 0.9rem; }
        .actions { margin-top: 1rem; }
        .actions a { margin-right: 1rem; color: #0066cc; text-decoration: none; }
        .actions a:hover { text-decoration: underline; }
        /* Monokai theme colors */
        .hll { background-color: #49483e; }
        .c { color: #75715e; } /* Comment */
        .err { color: #960050; background-color: #1e0010; } /* Error */
        .k { color: #66d9ef; } /* Keyword */
        .l { color: #ae81ff; } /* Literal */
        .n { color: #f8f8f2; } /* Name */
        .o { color: #f92672; } /* Operator */
        .p { color: #f8f8f2; } /* Punctuation */
        .cm { color: #75715e; } /* Comment.Multiline */
        .cp { color: #75715e; } /* Comment.Preproc */
        .c1 { color: #75715e; } /* Comment.Single */
        .cs { color: #75715e; } /* Comment.Special */
        .gd { color: #f92672; } /* Generic.Deleted */
        .ge { font-style: italic; } /* Generic.Emph */
        .gr { color: #f92672; } /* Generic.Error */
        .gh { color: #75715e; } /* Generic.Heading */
        .gi { color: #a6e22e; } /* Generic.Inserted */
        .go { color: #f8f8f2; } /* Generic.Output */
        .gp { color: #75715e; } /* Generic.Prompt */
        .gs { font-weight: bold; } /* Generic.Strong */
        .gu { color: #75715e; } /* Generic.Subheading */
        .gt { color: #f92672; } /* Generic.Traceback */
        .kc { color: #66d9ef; } /* Keyword.Constant */
        .kd { color: #66d9ef; } /* Keyword.Declaration */
        .kn { color: #f92672; } /* Keyword.Namespace */
        .kp { color: #66d9ef; } /* Keyword.Pseudo */
        .kr { color: #66d9ef; } /* Keyword.Reserved */
        .kt { color: #66d9ef; } /* Keyword.Type */
        .ld { color: #ae81ff; } /* Literal.Date */
        .m { color: #ae81ff; } /* Literal.Number */
        .s { color: #e6db74; } /* Literal.String */
        .na { color: #a6e22e; } /* Name.Attribute */
        .nb { color: #f8f8f2; } /* Name.Builtin */
        .nc { color: #a6e22e; } /* Name.Class */
        .no { color: #66d9ef; } /* Name.Constant */
        .nd { color: #a6e22e; } /* Name.Decorator */
        .ni { color: #f8f8f2; } /* Name.Entity */
        .ne { color: #a6e22e; } /* Name.Exception */
        .nf { color: #a6e22e; } /* Name.Function */
        .nl { color: #f8f8f2; } /* Name.Label */
        .nn { color: #f8f8f2; } /* Name.Namespace */
        .nx { color: #a6e22e; } /* Name.Other */
        .py { color: #f8f8f2; } /* Name.Property */
        .nt { color: #f92672; } /* Name.Tag */
        .nv { color: #f8f8f2; } /* Name.Variable */
        .ow { color: #f92672; } /* Operator.Word */
        .w { color: #f8f8f2; } /* Text.Whitespace */
        .mb { color: #ae81ff; } /* Literal.Number.Bin */
        .mf { color: #ae81ff; } /* Literal.Number.Float */
        .mh { color: #ae81ff; } /* Literal.Number.Hex */
        .mi { color: #ae81ff; } /* Literal.Number.Integer */
        .mo { color: #ae81ff; } /* Literal.Number.Oct */
        .sb { color: #e6db74; } /* Literal.String.Backtick */
        .sc { color: #e6db74; } /* Literal.String.Char */
        .sd { color: #e6db74; } /* Literal.String.Doc */
        .s2 { color: #e6db74; } /* Literal.String.Double */
        .se { color: #ae81ff; } /* Literal.String.Escape */
        .sh { color: #e6db74; } /* Literal.String.Heredoc */
        .si { color: #e6db74; } /* Literal.String.Interpol */
        .sx { color: #e6db74; } /* Literal.String.Other */
        .sr { color: #e6db74; } /* Literal.String.Regex */
        .s1 { color: #e6db74; } /* Literal.String.Single */
        .ss { color: #e6db74; } /* Literal.String.Symbol */
        .bp { color: #f8f8f2; } /* Name.Builtin.Pseudo */
        .vc { color: #f8f8f2; } /* Name.Variable.Class */
        .vg { color: #f8f8f2; } /* Name.Variable.Global */
        .vi { color: #f8f8f2; } /* Name.Variable.Instance */
        .il { color: #ae81ff; } /* Literal.Number.Integer.Long */
    </style>
</head>
<body>
    <div class="meta">
        ID: ` + paste.ID + ` | 
        Language: ` + paste.Language + ` | 
        Views: ` + strconv.Itoa(paste.ViewCount) + ` | 
        Created: ` + paste.CreatedAt.Format("2006-01-02 15:04:05") + `
    </div>
    <pre><code class="language-` + paste.Language + `">` + highlightedCode + `</code></pre>
    <div class="actions">
        <a href="` + paste.ID + `?raw=1">Raw</a>
        <a href="/api/pastes/` + paste.ID + `">JSON</a>
    </div>
</body>
</html>`
}
