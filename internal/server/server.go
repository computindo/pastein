// Package server menangani seluruh lapisan HTTP pastein: routing chi,
// handler burn-after-read, API snippet/file, static file, dan healthcheck.
//
// Kontrak perilaku v0.1.0 dibeakukan di server_test.go:
//   - burn FIRST DELIVERY WINS: marker Burned ditulis SEBELUM serve
//   - text baca kedua = 410 {"error":"burned"}, file baca kedua = 404
//   - burn memaksa TTL 3600s server-side (dropdown client diabaikan)
//   - metadata item di-keep sampai TTL habis (cleanup worker yang purge)
//   - ListRecent skip item yang sudah burned
package server

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"pastein/internal/logx"
	"pastein/internal/store"
)

// Handler menyimpan dependensi lapisan HTTP: store, base URL publik
// (dipakai menyusun URL response), batas upload, dan expiry default.
type Handler struct {
	staticDir     string
	store         *store.Storage
	baseURL       string
	maxUpload     int
	defaultExpiry int
}

// New membangun Handler siap pakai. STATIC_DIR dibaca dari environment
// dengan fallback ./static (dipakai untuk halaman dan file statis).
func New(store *store.Storage, baseURL string, maxUpload, defaultExpiry int) *Handler {
	return &Handler{
		staticDir: func() string {
			if v := os.Getenv("STATIC_DIR"); v != "" {
				return v
			}
			return "./static"
		}(),
		store:         store,
		baseURL:       baseURL,
		maxUpload:     maxUpload,
		defaultExpiry: defaultExpiry,
	}
}

// Router merakit seluruh route produksi chi beserta middleware
// request-logger dan Recoverer. Healthcheck tersedia di /healthz.
func (h *Handler) Router() chi.Router {
	r := chi.NewRouter()
	r.Use(requestLogger)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", h.Healthz)
	r.Get("/", h.ServeIndex)
	r.Get("/sw.js", h.ServeSW)
	r.Get("/manifest.webmanifest", h.ServeManifest)
	r.Get("/{slug}", h.ServeView)
	r.Post("/api/snippets", h.CreateSnippet)
	r.Post("/api/files", h.UploadFile)
	r.Get("/recent", h.GetRecentPage)
	r.Get("/api/recent", h.GetRecentAPI)
	r.Get("/api/snippets/{slug}", h.GetSnippet)
	r.Delete("/api/snippets/{slug}", h.DeleteSnippet)
	r.Get("/files/{slug}/{filename}", h.ServeFile)
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir(h.staticDir))))

	return r
}

// requestLogger mencatat setiap request kecuali noise yang tidak berguna
// di log: aset static (/static/...), service worker (/sw.js), manifest
// PWA, dan /healthz. Page view + API + file tetap tercatat; error 5xx
// selalu dicetak. Set PASTEIN_LOG_REQUESTS=1 untuk mencatat semuanya
// termasuk noise (debug).
func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		t := time.Now()
		next.ServeHTTP(ww, r)
		if isLogNoise(r.URL.Path) && ww.Status() < 500 && os.Getenv("PASTEIN_LOG_REQUESTS") != "1" {
			return
		}
		logx.Info("Request", fmt.Sprintf("%s %s — %d %dB %v",
			r.Method, r.URL.Path, ww.Status(), ww.BytesWritten(), time.Since(t).Round(time.Microsecond)))
	})
}

// isLogNoise melaporkan path yang terlalu ramai untuk dicatat (aset static,
// service worker, manifest, healthcheck).
func isLogNoise(path string) bool {
	return strings.HasPrefix(path, "/static/") ||
		strings.HasPrefix(path, "/icons/") ||
		path == "/healthz" ||
		path == "/sw.js" ||
		path == "/manifest.webmanifest" ||
		path == "/favicon.ico"
}

// Healthz liveness endpoint untuk uptime monitor; selalu 200 selama
// proses hidup.
func (h *Handler) Healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}
