package server

import (
	"crypto/rand"
	"encoding/json"
	"net/http"

	"pastein/internal/logx"
)

// generateSlug membuat slug 8 karakter alfanumerik dari crypto/rand.
// Sampling memakai rejection threshold (max = 256 - 256 % len(charset))
// agar distribusi karakter bebas bias modulo.
func generateSlug() string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	const max = 256 - (256 % len(charset)) // rejection threshold: sampling bebas bias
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

// ServeIndex mengirim halaman utama (form paste/upload).
func (h *Handler) ServeIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, h.staticDir+"/index.html")
}

// PWA: service worker & manifest HARUS dilayani dari root agar scope '/' mengontrol semua halaman.
func (h *Handler) ServeSW(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Service-Worker-Allowed", "/")
	http.ServeFile(w, r, h.staticDir+"/sw.js")
}

// ServeManifest mengirim PWA manifest dari root.
func (h *Handler) ServeManifest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/manifest+webmanifest")
	http.ServeFile(w, r, h.staticDir+"/manifest.webmanifest")
}

// ServeView mengirim halaman view statis; data snippet diambil client
// dari /api/snippets/{slug}.
func (h *Handler) ServeView(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, h.staticDir+"/view.html")
}

// ServeFile mengirim isi file upload milik sebuah slug.
//
// Burn (file): marker Burned ditulis SEBELUM serve — pembaca pertama
// tetap dapat isi, berikutnya 404 persis ("gak bisa di serve lagi").
// Metadata di-keep sampai TTL habis (cleanup expiry yang purge total);
// isi sudah tidak bisa di-serve lagi.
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

	if item.Burn && item.Burned {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	if item.Burn {
		item.Burned = true
		if err := h.store.Save(item); err != nil {
			logx.Error("Burn", "failed to mark file "+slug+": "+err.Error())
		} else {
			logx.Info("Burn", "file "+slug+" burned on first serve")
		}
	}

	http.ServeFile(w, r, item.FilePath)
}

// GetRecentPage mengirim halaman daftar snippet terbaru.
func (h *Handler) GetRecentPage(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, h.staticDir+"/recent.html")
}

// GetRecentAPI mengembalikan daftar item belum-expired (burned diskip)
// sebagai JSON, terbaru dulu.
func (h *Handler) GetRecentAPI(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListRecent()
	if err != nil {
		logx.Error("recent", "failed to list recent: "+err.Error())
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}
