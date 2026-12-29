package feed

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

type apiError struct {
	Status int
	Code   string
	Reason string
}

func (e *apiError) Error() string { return e.Code + ": " + e.Reason }

type Server struct {
	cfg     Config
	items   []Item
	uploads *uploadStore
}

// NewHandler 组装 BFF。cfg 为默认值时：60 条数据、重试 3 次（Base 50ms / Max 400ms）。
func NewHandler(cfg Config) http.Handler {
	if cfg.Items <= 0 {
		cfg.Items = defaultItems
	}
	if cfg.Retry.Attempts <= 0 {
		cfg.Retry = RetryPolicy{Attempts: 3, Base: 50 * time.Millisecond, Max: 400 * time.Millisecond}
	}
	s := &Server{cfg: cfg, items: SeedItems(cfg.Items), uploads: newUploadStore()}
	return withGzip(s)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/healthz":
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	case r.URL.Path == "/api/v1/feed":
		if r.Method != http.MethodGet {
			writeErr(w, &apiError{405, "METHOD_NOT_ALLOWED", r.Method})
			return
		}
		s.handleList(w, r)
	case r.URL.Path == "/api/v1/feed/detail":
		if r.Method != http.MethodGet {
			writeErr(w, &apiError{405, "METHOD_NOT_ALLOWED", r.Method})
			return
		}
		s.handleDetail(w, r)
	case r.URL.Path == "/api/v1/feed/export":
		if r.Method != http.MethodGet {
			writeErr(w, &apiError{405, "METHOD_NOT_ALLOWED", r.Method})
			return
		}
		s.handleExport(w, r)
	case strings.HasPrefix(r.URL.Path, "/api/v1/upload/"):
		s.handleUpload(w, r)
	default:
		writeErr(w, &apiError{404, "NOT_FOUND", r.URL.Path})
	}
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	tier, aerr := ResolveTier(r)
	if aerr != nil {
		writeErr(w, aerr)
		return
	}
	offset, size, aerr := parsePaging(r)
	if aerr != nil {
		writeErr(w, aerr)
		return
	}
	b := s.listBytes(tier, offset, size)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write(b)
}

func (s *Server) handleDetail(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if !validItemID(id) {
		writeErr(w, &apiError{400, "BAD_ARG", "id must match ITEM-nnnn"})
		return
	}
	body, status, aerr := s.upstreamGet(r.Context(), "/items/"+id)
	if aerr != nil {
		writeErr(w, aerr)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	w.Write(body)
}

func validItemID(id string) bool {
	if len(id) != 9 || !strings.HasPrefix(id, "ITEM-") {
		return false
	}
	for i := 5; i < 9; i++ {
		if id[i] < '0' || id[i] > '9' {
			return false
		}
	}
	return true
}

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	if f := r.URL.Query().Get("format"); f != "" && f != "txt" {
		writeErr(w, &apiError{400, "BAD_FORMAT", "format must be txt"})
		return
	}
	var b strings.Builder
	for i, it := range s.items {
		if i >= 5 {
			break
		}
		b.WriteString(it.ID)
		b.WriteString("|")
		b.WriteString(it.Title)
		b.WriteString("|")
		b.WriteString(it.Summary)
		b.WriteString("\n")
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	io.WriteString(w, b.String())
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		b = []byte(`{"error":{"code":"INTERNAL","reason":"marshal"}}`)
		status = 500
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	w.Write(b)
}

func writeErr(w http.ResponseWriter, e *apiError) {
	writeJSON(w, e.Status, map[string]any{
		"error": map[string]string{"code": e.Code, "reason": e.Reason},
	})
}
