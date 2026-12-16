package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"pastein/internal/logx"
	"pastein/internal/store"
)

// SnippetRequest adalah payload POST /api/snippets.
type SnippetRequest struct {
	Content   string `json:"content"`
	Language  string `json:"language"`
	ExpiresIn int    `json:"expires_in"`
	Burn      bool   `json:"burn"`
}

// SnippetResponse dikembalikan oleh create snippet maupun upload file.
type SnippetResponse struct {
	Slug      string     `json:"slug"`
	URL       string     `json:"url"`
	ExpiresAt *time.Time `json:"expires_at"`
	Type      string     `json:"type"`
	Burn      bool       `json:"burn"`
}

// CreateSnippet membuat snippet text baru.
//
// Burn after read: TTL dipaksa 1 jam (3600s) — snippet dihapus otomatis
// walau tak pernah dibaca; nilai expires_in dari client diabaikan.
func (h *Handler) CreateSnippet(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1MB limit
	var req SnippetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	if req.Language == "" {
		req.Language = "plaintext"
	}
	// Burn after read: TTL dipaksa 1 jam (3600s) — dihapus otomatis walau tak pernah dibaca
	if req.Burn {
		req.ExpiresIn = 3600
	}
	permanent := req.ExpiresIn == 0

	slug := generateSlug()
	var expiresAt string
	var expiresTime *time.Time
	if !permanent {
		t := time.Now().Add(time.Duration(req.ExpiresIn) * time.Second)
		expiresAt = t.Format(time.RFC3339)
		expiresTime = &t
	}

	for i := 0; i < 3; i++ {
		if !h.store.Exists(slug) {
			break
		}
		slug = generateSlug()
		if i == 2 {
			http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
			return
		}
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

	// pastein-domain-log (16-12-26): keterangan submit terbaca untuk debug —
	// jam ada di timestamp baris, isi paste tidak pernah dicatat (hanya jumlah kata).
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

// UploadFile menerima multipart upload file ke /api/files dengan batas
// MAX_UPLOAD_SIZE (8MB buffer memori, sisanya spill ke temp file).
// Burn after read: TTL dipaksa 1 jam — dihapus otomatis walau tak pernah dibaca.
func (h *Handler) UploadFile(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, int64(h.maxUpload))
	if err := r.ParseMultipartForm(8 << 20); err != nil { // 8MB memory buffer, sisanya spill ke temp file
		http.Error(w, `{"error":"content too large"}`, http.StatusRequestEntityTooLarge)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}
	defer file.Close()

	expiresInStr := r.FormValue("expires_in")
	expiresIn := h.defaultExpiry
	if expiresInStr != "" {
		expiresIn, _ = strconv.Atoi(expiresInStr)
	}

	// Burn after read: TTL dipaksa 1 jam — dihapus otomatis walau tak pernah dibaca
	burn := r.FormValue("burn") == "1"
	if burn {
		expiresIn = 3600
	}

	slug := generateSlug()
	permanent := expiresIn == 0
	var expiresAt string
	var expiresTime *time.Time
	if !permanent {
		t := time.Now().Add(time.Duration(expiresIn) * time.Second)
		expiresAt = t.Format(time.RFC3339)
		expiresTime = &t
	}

	os.MkdirAll(h.store.UploadsDir(), 0755)
	filename := fmt.Sprintf("%s_%s", slug, filepath.Base(header.Filename))
	filePath := filepath.Join(h.store.UploadsDir(), filename)

	dst, err := os.Create(filePath)
	if err != nil {
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	size, err := io.Copy(dst, file)
	if err != nil {
		os.Remove(filePath)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	for i := 0; i < 3; i++ {
		if !h.store.Exists(slug) {
			break
		}
		slug = generateSlug()
		filename = fmt.Sprintf("%s_%s", slug, filepath.Base(header.Filename))
		filePath = filepath.Join(h.store.UploadsDir(), filename)
		if i == 2 {
			os.Remove(filePath)
			http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
			return
		}
	}

	now := time.Now().Format(time.RFC3339)
	item := &store.Item{
		Slug:      slug,
		Type:      "file",
		Filename:  header.Filename,
		FilePath:  filePath,
		FileSize:  size,
		MimeType:  header.Header.Get("Content-Type"),
		Permanent: permanent,
		Burn:      burn,
		CreatedAt: now,
		ExpiresAt: expiresAt,
	}

	if err := h.store.Save(item); err != nil {
		os.Remove(filePath)
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	// pastein-domain-log (16-12-26): keterangan upload terbaca untuk debug;
	// nama file asli hanya pada level Debug.
	logx.InfoF("Create", "file uploaded",
		fmt.Sprintf("ip=%s", clientIP(r)),
		fmt.Sprintf("slug=%s", slug),
		fmt.Sprintf("size=%d", size),
		fmt.Sprintf("burn=%v", burn),
		fmt.Sprintf("ttl=%s", ttlLabel(expiresIn, permanent)),
	)
	logx.DebugF("Create", "file detail",
		fmt.Sprintf("slug=%s", slug),
		fmt.Sprintf("filename=%s", header.Filename),
	)

	resp := SnippetResponse{
		Slug:      slug,
		URL:       h.baseURL + "/" + slug,
		ExpiresAt: expiresTime,
		Type:      "file",
		Burn:      burn,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// ttlLabel memformat kedaluwarsa untuk field log: jam bila habis dibagi
// 3600, detik bila tidak, "permanent" untuk item permanen.
func ttlLabel(seconds int, permanent bool) string {
	if permanent {
		return "permanent"
	}
	if seconds%3600 == 0 {
		return fmt.Sprintf("%dh", seconds/3600)
	}
	return fmt.Sprintf("%ds", seconds)
}
