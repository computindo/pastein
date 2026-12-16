package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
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
	// pastein-domain-log (16-12-26): field slug/ip pada log Burn dan Delete.
	if item.Burn {
		item.Burned = true
		if err := h.store.Save(item); err != nil {
			logx.ErrorF("Burn", "failed to mark "+slug+": "+err.Error(),
				fmt.Sprintf("slug=%s", slug), fmt.Sprintf("ip=%s", clientIP(r)))
		} else {
			logx.InfoF("Burn", "text "+slug+" burned on first serve",
				fmt.Sprintf("slug=%s", slug), fmt.Sprintf("ip=%s", clientIP(r)))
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

// ServeView merender halaman detail snippet secara server-side.
//
// Burn (text): view page adalah jalur delivery pertama — marker Burned
// ditulis SEBELUM konten dirender (first delivery wins), baca berikutnya
// via halaman maupun API sama-sama dapat 410. Untuk file, burn tetap
// terjadi saat download (ServeFile), bukan saat halaman dibuka.
func (h *Handler) ServeView(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	item, err := h.store.Get(slug)
	if err != nil {
		renderError(w, http.StatusNotFound, "Snippet tidak ditemukan atau sudah dihapus.")
		return
	}

	if !item.Permanent && item.ExpiresAt != "" {
		if expires, e := time.Parse(time.RFC3339, item.ExpiresAt); e == nil && time.Now().After(expires) {
			renderError(w, http.StatusGone, "Snippet sudah expired dan dihapus dari server.")
			return
		}
	}

	if item.Burn && item.Burned {
		renderError(w, http.StatusGone, "Snippet diburn setelah dibaca sekali — isinya tidak lagi tersedia.")
		return
	}

	if item.Burn && item.Type == "text" {
		item.Burned = true
		if err := h.store.Save(item); err != nil {
			logx.ErrorF("Burn", "failed to mark page "+slug+": "+err.Error(),
				fmt.Sprintf("slug=%s", slug), fmt.Sprintf("ip=%s", clientIP(r)))
		} else {
			logx.InfoF("Burn", "page "+slug+" burned on first view",
				fmt.Sprintf("slug=%s", slug), fmt.Sprintf("ip=%s", clientIP(r)))
		}
	}

	// Tombol back selalu menuju menu recent: halaman view sering dibuka
	// langsung (link dibagikan) tanpa referer, jadi referer tidak diandalkan.
	backURL := "/recent"

	d := viewData{
		Slug:      item.Slug,
		Title:     item.Slug,
		IsFile:    item.Type == "file",
		Content:   item.Content,
		Language:  item.Language,
		Filename:  item.Filename,
		Mime:      item.MimeType,
		Size:      item.FileSize,
		CreatedAt: item.CreatedAt,
		Burn:      item.Burn,
		BackURL:   backURL,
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

	renderView(w, d)
}

// GetRecentPage merender halaman daftar item aktif (burned & expired
// sudah difilter oleh ListRecent).
func (h *Handler) GetRecentPage(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListRecent()
	if err != nil {
		logx.ErrorF("recent", "failed to list recent: "+err.Error(),
			fmt.Sprintf("ip=%s", clientIP(r)))
		renderError(w, http.StatusInternalServerError, "Gagal membaca daftar item.")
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

	renderRecent(w, recentData{Items: rows})
}

// DeleteSnippet menghapus item (metadata + file upload) via API.
// Satu-satunya jalur hapus untuk item Permanen (cleanup worker hanya
// membuang item expired non-permanent).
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

// titleFromContent merapikan konten jadi judul satu baris (maks 50 rune).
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

// humanSize memformat byte menjadi satuan pendek (B/KB/MB/GB).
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
