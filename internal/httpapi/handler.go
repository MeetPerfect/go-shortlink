package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/MeetPerfect/go-shortlink/internal/shorturl"
)

type Handler struct {
	svc     *shorturl.Service
	baseURL string
}

func NewHandler(svc *shorturl.Service, baseURL string) *Handler {
	return &Handler{svc: svc, baseURL: strings.TrimRight(baseURL, "/")}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

type createRequest struct {
	URL       string `json:"url"`
	Code      string `json:"code,omitempty"`
	ExpiresIn *int64 `json:"expires_in,omitempty"` // 秒
}

type createResponse struct {
	Code      string `json:"code"`
	ShortURL  string `json:"short_url"`
	URL       string `json:"url"`
	Clicks    int64  `json:"clicks"`
	ExpiresAt any    `json:"expires_at,omitempty"`
}

func toResponse(l *shorturl.Link, baseURL string) createResponse {
	return createResponse{
		Code: l.Code, ShortURL: baseURL + "/" + l.Code,
		URL: l.URL, Clicks: l.Clicks, ExpiresAt: l.ExpiresAt,
	}
}

// Create POST /api/v1/links
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	link, err := h.svc.Create(shorturl.CreateInput{
		URL: req.URL, Code: req.Code, ExpiresIn: req.ExpiresIn,
	})
	if err != nil {
		switch {
		case errors.Is(err, shorturl.ErrCodeExists):
			writeError(w, http.StatusConflict, "code already exists")
		default:
			writeError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusCreated, toResponse(link, h.baseURL))
}

// Redirect GET /{code}，302 跳转，并计一次点击
func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimPrefix(r.URL.Path, "/")
	// 排除掉 /healthz、/api/ 等非短码路径
	if code == "" || strings.Contains(code, "/") {
		http.NotFound(w, r)
		return
	}
	link, err := h.svc.Resolve(code)
	if err != nil {
		switch {
		case errors.Is(err, shorturl.ErrNotFound):
			http.NotFound(w, r)
		case errors.Is(err, shorturl.ErrExpired):
			writeError(w, http.StatusGone, "link expired")
		default:
			writeError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	http.Redirect(w, r, link.URL, http.StatusFound)
}

// Stats GET /api/v1/links/{code}，只读，不计点击
func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimPrefix(r.URL.Path, "/api/v1/links/")
	if code == "" || strings.Contains(code, "/") {
		http.NotFound(w, r)
		return
	}
	link, err := h.svc.Stats(code)
	if err != nil {
		switch {
		case errors.Is(err, shorturl.ErrNotFound):
			writeError(w, http.StatusNotFound, "link not found")
		case errors.Is(err, shorturl.ErrExpired):
			writeError(w, http.StatusGone, "link expired")
		default:
			writeError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	writeJSON(w, http.StatusOK, toResponse(link, h.baseURL))
}

// Health GET /healthz，给 Docker / 负载均衡做健康检查
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
