package server

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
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
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, h.staticDir+"/index.html")
}

// PWA: service worker & manifest HARUS dilayani dari root agar scope '/' mengontrol semua halaman.
func (h *Handler) ServeSW(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Service-Worker-Allowed", "/")
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, h.staticDir+"/sw.js")
}

// ServeManifest mengirim PWA manifest dari root.
func (h *Handler) ServeManifest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/manifest+webmanifest")
	http.ServeFile(w, r, h.staticDir+"/manifest.webmanifest")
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
	// pastein-domain-log (16-12-26): field slug/ip pada log Burn file.
	if item.Burn {
		item.Burned = true
		if err := h.store.Save(item); err != nil {
			logx.ErrorF("Burn", "failed to mark file "+slug+": "+err.Error(),
				fmt.Sprintf("slug=%s", slug), fmt.Sprintf("ip=%s", clientIP(r)))
		} else {
			logx.InfoF("Burn", "file "+slug+" burned on first serve",
				fmt.Sprintf("slug=%s", slug), fmt.Sprintf("ip=%s", clientIP(r)))
		}
	}

	http.ServeFile(w, r, item.FilePath)
}

// GetRecentAPI mengembalikan daftar item belum-expired (burned diskip)
// sebagai JSON, terbaru dulu.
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
