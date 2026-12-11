package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"time"

	"pastein/internal/logx"
)

// GetSnippet mengirim metadata (dan isi, bila text) sebuah snippet.
//
// Burn (text): marker SEBELUM serve — menutup race double-read (tercepat
// menang). Metadata di-keep sampai TTL habis supaya baca kedua dapat 410
// "burned" (bukan 404 generik); isi sudah tidak bisa di-serve lagi.
// Cleanup expiry yang purge total saat TTL habis.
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
	if item.Burn {
		item.Burned = true
		if err := h.store.Save(item); err != nil {
			logx.Error("Burn", "failed to mark "+slug+": "+err.Error())
		}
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
		resp["content"] = item.Content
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
