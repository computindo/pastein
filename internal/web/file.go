package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"pastein/internal/logx"
	"pastein/internal/store"
)

// UploadFile handles multipart file uploads to POST /api/files.
// When burn is true, expiresIn is forced to 0 (permanent until first download).
func (h *Handler) UploadFile(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, int64(h.maxUpload))
	defer func() {
		if r.MultipartForm != nil {
			r.MultipartForm.RemoveAll()
		}
	}()
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			http.Error(w, `{"error":"content too large"}`, http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	_, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	expiresIn := h.defaultExpiry
	if expiresInStr := r.FormValue("expires_in"); expiresInStr != "" {
		if v, err := strconv.Atoi(expiresInStr); err == nil {
			expiresIn = v
		}
	}

	burn := r.FormValue("burn") == "1" || r.FormValue("burn") == "true"
	if burn {
		expiresIn = 0
	}

	item, err := h.saveFileHeader(header, expiresIn, burn)
	if err != nil {
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}

	logx.InfoF("Create", "file uploaded",
		fmt.Sprintf("ip=%s", clientIP(r)),
		fmt.Sprintf("slug=%s", item.Slug),
		fmt.Sprintf("size=%d", item.FileSize),
		fmt.Sprintf("burn=%v", burn),
		fmt.Sprintf("ttl=%s", ttlLabel(expiresIn, item.Permanent)),
	)
	logx.DebugF("Create", "file detail",
		fmt.Sprintf("slug=%s", item.Slug),
		fmt.Sprintf("filename=%s", item.Filename),
	)

	var expiresTime *time.Time
	if !item.Permanent && item.ExpiresAt != "" {
		if t, err := time.Parse(time.RFC3339, item.ExpiresAt); err == nil {
			expiresTime = &t
		}
	}

	resp := SnippetResponse{
		Slug:      item.Slug,
		URL:       h.baseURL + "/" + item.Slug,
		ExpiresAt: expiresTime,
		Type:      "file",
		Burn:      burn,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) saveFileHeader(header *multipart.FileHeader, expiresIn int, burn bool) (*store.Item, error) {
	src, err := header.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	slug, err := h.uniqueSlug()
	if err != nil {
		return nil, err
	}

	permanent := expiresIn == 0
	var expiresAt string
	if !permanent {
		t := time.Now().Add(time.Duration(expiresIn) * time.Second)
		expiresAt = t.Format(time.RFC3339)
	}

	if err := os.MkdirAll(h.store.UploadsDir(), 0755); err != nil {
		return nil, err
	}

	filename := fmt.Sprintf("%s_%s", slug, filepath.Base(header.Filename))
	filePath := filepath.Join(h.store.UploadsDir(), filename)

	dst, err := os.Create(filePath)
	if err != nil {
		return nil, err
	}

	size, copyErr := io.Copy(dst, src)
	closeErr := dst.Close()
	if copyErr != nil || closeErr != nil {
		os.Remove(filePath)
		if copyErr != nil {
			return nil, copyErr
		}
		return nil, closeErr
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
		return nil, err
	}

	return item, nil
}

// ServeFile streams an uploaded file for a slug.
// For burn-after-read files, filePath is captured, Burned=true and FilePath=""
// are persisted before serving, the file handle is explicitly closed after
// http.ServeContent, and os.Remove(filePath) deletes the payload from disk.
func (h *Handler) ServeFile(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	item, err := h.store.Get(slug)
	if err != nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}

	if item.Type != "file" {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}

	if !item.Permanent && item.ExpiresAt != "" {
		if expires, err := time.Parse(time.RFC3339, item.ExpiresAt); err == nil && time.Now().After(expires) {
			http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
			return
		}
	}

	if item.Burn && item.Burned {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}

	filePath := item.FilePath
	if filePath == "" {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}

	if item.Burn {
		item.Burned = true
		item.FilePath = ""
		if err := h.store.Save(item); err != nil {
			logx.ErrorF("Burn", "failed to mark file "+slug+": "+err.Error(),
				fmt.Sprintf("slug=%s", slug), fmt.Sprintf("ip=%s", clientIP(r)))
			http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
			return
		}
		logx.InfoF("Burn", "file "+slug+" burned on first serve",
			fmt.Sprintf("slug=%s", slug), fmt.Sprintf("ip=%s", clientIP(r)))
	}

	f, err := os.Open(filePath)
	if err != nil {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	stat, err := f.Stat()
	if err != nil || stat.IsDir() {
		f.Close()
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}

	if item.MimeType != "" {
		w.Header().Set("Content-Type", item.MimeType)
	}
	http.ServeContent(w, r, item.Filename, stat.ModTime(), f)
	f.Close()

	if item.Burn {
		_ = os.Remove(filePath)
	}
}

func ttlLabel(seconds int, permanent bool) string {
	if permanent {
		return "permanent"
	}
	if seconds%3600 == 0 {
		return fmt.Sprintf("%dh", seconds/3600)
	}
	return fmt.Sprintf("%ds", seconds)
}
