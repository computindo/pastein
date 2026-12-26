package web

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"pastein/internal/logx"
	"pastein/internal/store"
)

// SnippetRequest is the JSON payload for POST /api/snippets.
type SnippetRequest struct {
	Content   string `json:"content"`
	Language  string `json:"language"`
	ExpiresIn int    `json:"expires_in"`
	Burn      bool   `json:"burn"`
}

// SnippetResponse is returned by both snippet creation and file upload APIs.
type SnippetResponse struct {
	Slug      string     `json:"slug"`
	URL       string     `json:"url"`
	ExpiresAt *time.Time `json:"expires_at"`
	Type      string     `json:"type"`
	Burn      bool       `json:"burn"`
}

func generateSlug() string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	const max = 256 - (256 % len(charset))
	slug := make([]byte, 8)
	buf := make([]byte, 16)
	i := 0
	for i < len(slug) {
		_, _ = rand.Read(buf)
		for _, b := range buf {
			if i == len(slug) {
				break
			}
			if int(b) < max {
				slug[i] = charset[int(b)%len(charset)]
				i++
			}
		}
	}
	return string(slug)
}

func (h *Handler) uniqueSlug() (string, error) {
	for i := 0; i < 5; i++ {
		slug := generateSlug()
		if !h.store.Exists(slug) {
			return slug, nil
		}
	}
	return "", errors.New("failed to allocate unique slug")
}

// CreateSnippet creates a new text snippet.
// When burn is true, expires_in is forced to 0 (permanent until first read).
func (h *Handler) CreateSnippet(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req SnippetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	if req.Language == "" {
		req.Language = "plaintext"
	}
	if req.Burn {
		req.ExpiresIn = 0
	}
	permanent := req.ExpiresIn == 0

	slug, err := h.uniqueSlug()
	if err != nil {
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	var expiresAt string
	var expiresTime *time.Time
	if !permanent {
		t := time.Now().Add(time.Duration(req.ExpiresIn) * time.Second)
		expiresAt = t.Format(time.RFC3339)
		expiresTime = &t
	}

	now := time.Now().Format(time.RFC3339)
	item := &store.Item{
		Slug:      slug,
		Type:      "text",
		Content:   req.Content,
		Language:  req.Language,
		Permanent: permanent,
		Burn:      req.Burn,
		CreatedAt: now,
		ExpiresAt: expiresAt,
	}

	if err := h.store.Save(item); err != nil {
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	logx.InfoF("Create", "text submitted",
		fmt.Sprintf("ip=%s", clientIP(r)),
		fmt.Sprintf("slug=%s", slug),
		fmt.Sprintf("words=%d", len(strings.Fields(req.Content))),
		fmt.Sprintf("burn=%v", req.Burn),
		fmt.Sprintf("ttl=%s", ttlLabel(req.ExpiresIn, permanent)),
		fmt.Sprintf("lang=%s", req.Language),
	)

	resp := SnippetResponse{
		Slug:      slug,
		URL:       h.baseURL + "/" + slug,
		ExpiresAt: expiresTime,
		Type:      "text",
		Burn:      req.Burn,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// GetSnippet returns snippet metadata (and text content) as JSON.
// For burn-after-read text snippets, content is captured, Burned=true and
// Content="" are persisted before serving, and subsequent reads return 410.
func (h *Handler) GetSnippet(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	item, err := h.store.Get(slug)
	if err != nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}

	if !item.Permanent && item.ExpiresAt != "" {
		expires, err := time.Parse(time.RFC3339, item.ExpiresAt)
		if err == nil && time.Now().After(expires) {
			http.Error(w, `{"error":"expired"}`, http.StatusGone)
			return
		}
	}

	if item.Burn && item.Burned {
		http.Error(w, `{"error":"burned"}`, http.StatusGone)
		return
	}

	content := item.Content
	if item.Burn && item.Type == "text" {
		item.Burned = true
		item.Content = ""
		if err := h.store.Save(item); err != nil {
			logx.ErrorF("Burn", "failed to mark "+slug+": "+err.Error(),
				fmt.Sprintf("slug=%s", slug), fmt.Sprintf("ip=%s", clientIP(r)))
			http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
			return
		}
		logx.InfoF("Burn", "text "+slug+" burned on first serve",
			fmt.Sprintf("slug=%s", slug), fmt.Sprintf("ip=%s", clientIP(r)))
	}

	resp := map[string]interface{}{
		"slug":       item.Slug,
		"type":       item.Type,
		"created_at": item.CreatedAt,
		"permanent":  item.Permanent,
		"burn":       item.Burn,
	}

	if !item.Permanent && item.ExpiresAt != "" {
		resp["expires_at"] = item.ExpiresAt
	}

	if item.Type == "text" {
		resp["content"] = content
		resp["language"] = item.Language
	}

	if item.Type == "file" {
		resp["filename"] = item.Filename
		resp["mime_type"] = item.MimeType
		resp["file_size"] = item.FileSize
		resp["url"] = h.baseURL + "/files/" + item.Slug + "/" + url.PathEscape(item.Filename)
	}

	data, err := json.Marshal(resp)
	if err != nil {
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

// ServeView renders the snippet detail page server-side.
// For burn-after-read text snippets, content is captured and Burned=true +
// Content="" are persisted before rendering; file items are never burned here.
func (h *Handler) ServeView(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	item, err := h.store.Get(slug)
	if err != nil {
		h.renderError(w, http.StatusNotFound, "Snippet tidak ditemukan atau sudah dihapus.")
		return
	}

	if !item.Permanent && item.ExpiresAt != "" {
		if expires, e := time.Parse(time.RFC3339, item.ExpiresAt); e == nil && time.Now().After(expires) {
			h.renderError(w, http.StatusGone, "Snippet sudah expired dan dihapus dari server.")
			return
		}
	}

	if item.Burn && item.Burned {
		h.renderError(w, http.StatusGone, "Snippet diburn setelah dibaca sekali — isinya tidak lagi tersedia.")
		return
	}

	content := item.Content
	if item.Burn && item.Type == "text" {
		item.Burned = true
		item.Content = ""
		if err := h.store.Save(item); err != nil {
			logx.ErrorF("Burn", "failed to mark page "+slug+": "+err.Error(),
				fmt.Sprintf("slug=%s", slug), fmt.Sprintf("ip=%s", clientIP(r)))
			h.renderError(w, http.StatusInternalServerError, "Gagal memproses snippet.")
			return
		}
		logx.InfoF("Burn", "page "+slug+" burned on first view",
			fmt.Sprintf("slug=%s", slug), fmt.Sprintf("ip=%s", clientIP(r)))
	}

	d := viewData{
		Slug:      item.Slug,
		Title:     item.Slug,
		IsFile:    item.Type == "file",
		Content:   content,
		Language:  item.Language,
		Filename:  item.Filename,
		Mime:      item.MimeType,
		Size:      item.FileSize,
		CreatedAt: item.CreatedAt,
		Burn:      item.Burn,
		BackURL:   "/recent",
	}
	if item.Type == "file" {
		d.Title = item.Filename
		d.FileURL = "/files/" + item.Slug + "/" + url.PathEscape(item.Filename)
	}
	if !item.Permanent && item.ExpiresAt != "" {
		if expires, e := time.Parse(time.RFC3339, item.ExpiresAt); e == nil {
			d.ExpiresAtUnix = expires.Unix()
		}
	}

	h.renderView(w, d)
}

// GetRecentPage renders the active recent items page.
func (h *Handler) GetRecentPage(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListRecent()
	if err != nil {
		logx.ErrorF("recent", "failed to list recent: "+err.Error(),
			fmt.Sprintf("ip=%s", clientIP(r)))
		h.renderError(w, http.StatusInternalServerError, "Gagal membaca daftar item.")
		return
	}

	rows := make([]*recentRow, 0, len(items))
	for _, it := range items {
		title := "(kosong)"
		if it.Type == "file" {
			title = it.Filename + " (" + humanSize(it.FileSize) + ")"
		} else if it.Content != "" {
			title = titleFromContent(it.Content)
		}
		rows = append(rows, &recentRow{
			Slug:      it.Slug,
			Type:      it.Type,
			Title:     title,
			CreatedAt: it.CreatedAt,
			ExpiresAt: it.ExpiresAt,
			Permanent: it.Permanent,
		})
	}

	h.renderRecent(w, recentData{Items: rows})
}

// GetRecentAPI returns active non-burned items as JSON, newest first.
func (h *Handler) GetRecentAPI(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListRecent()
	if err != nil {
		logx.ErrorF("recent", "failed to list recent: "+err.Error(),
			fmt.Sprintf("ip=%s", clientIP(r)))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

// DeleteSnippet deletes an item (metadata and uploaded file) by slug.
func (h *Handler) DeleteSnippet(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	if _, err := h.store.Get(slug); err != nil {
		logx.WarnF("Delete", "not found",
			fmt.Sprintf("slug=%s", slug), fmt.Sprintf("ip=%s", clientIP(r)))
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	if err := h.store.Delete(slug); err != nil {
		logx.ErrorF("Delete", "failed to delete "+slug+": "+err.Error(),
			fmt.Sprintf("slug=%s", slug), fmt.Sprintf("ip=%s", clientIP(r)))
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}
	logx.InfoF("Delete", "deleted "+slug,
		fmt.Sprintf("slug=%s", slug), fmt.Sprintf("ip=%s", clientIP(r)))
	w.WriteHeader(http.StatusNoContent)
}

func titleFromContent(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if s == "" {
		return "(kosong)"
	}
	r := []rune(s)
	if len(r) > 50 {
		return string(r[:50]) + "…"
	}
	return s
}

func humanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}
