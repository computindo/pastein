// Package web implements the HTTP layer for pastein: chi routing,
// server-rendered HTML templates, Vite asset serving, PWA endpoints,
// Web Share Target handling, and burn-after-read snippet/file APIs.
package web

import (
	"fmt"
	"html/template"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"pastein/internal/logx"
	"pastein/internal/store"
)

// Handler holds dependencies for HTTP request handling.
type Handler struct {
	store         *store.Storage
	baseURL       string
	maxUpload     int
	defaultExpiry int
	manifest      viteManifest
	tmplHome      *template.Template
	tmplView      *template.Template
	tmplRecent    *template.Template
	tmplError     *template.Template
}

// New constructs a Handler, loads the Vite asset manifest from public.FS,
// and parses HTML templates from templates.Files.
func New(store *store.Storage, baseURL string, maxUpload, defaultExpiry int) *Handler {
	h := &Handler{
		store:         store,
		baseURL:       strings.TrimRight(baseURL, "/"),
		maxUpload:     maxUpload,
		defaultExpiry: defaultExpiry,
		manifest:      loadManifest(),
	}
	h.parseTemplates()
	return h
}

// Router builds the chi router with request logging, panic recovery,
// HTML pages, PWA endpoints, share target, and JSON/file APIs.
func (h *Handler) Router() chi.Router {
	r := chi.NewRouter()
	r.Use(requestLogger)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", h.Healthz)
	r.Get("/", h.ServeHome)
	r.Get("/recent", h.GetRecentPage)
	r.Get("/sw.js", h.ServeSW)
	r.Get("/manifest.webmanifest", h.ServeManifest)
	r.Get("/favicon.ico", h.ServeFavicon)
	r.Get("/share", h.ServeShareRedirect)
	r.Post("/share", h.Share)
	r.Post("/api/snippets", h.CreateSnippet)
	r.Post("/api/files", h.UploadFile)
	r.Get("/api/recent", h.GetRecentAPI)
	r.Get("/api/snippets/{slug}", h.GetSnippet)
	r.Delete("/api/snippets/{slug}", h.DeleteSnippet)
	r.Get("/files/{slug}/{filename}", h.ServeFile)
	r.Get("/assets/*", h.ServeAssets)
	r.Get("/icons/*", h.ServeIcons)
	r.Get("/{slug}", h.ServeView)

	return r
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		t := time.Now()
		next.ServeHTTP(ww, r)

		status := ww.Status()
		route := chi.RouteContext(r.Context()).RoutePattern()
		if route == "" {
			route = r.URL.Path
		}
		fields := []string{
			fmt.Sprintf("route=%s", route),
			fmt.Sprintf("status=%d", status),
			fmt.Sprintf("bytes=%d", ww.BytesWritten()),
			fmt.Sprintf("ms=%d", time.Since(t).Milliseconds()),
			fmt.Sprintf("ip=%s", clientIP(r)),
		}
		msg := fmt.Sprintf("%s %s", r.Method, r.URL.Path)

		switch {
		case status >= 500:
			logx.ErrorF("Request", msg, fields...)
		case isLogNoise(r.URL.Path):
			if os.Getenv("PASTEIN_LOG_REQUESTS") == "1" {
				logx.InfoF("Request", msg, fields...)
			} else {
				logx.DebugF("Request", msg, fields...)
			}
		case status >= 400:
			logx.WarnF("Request", msg, fields...)
		case isPageView(r.URL.Path):
			logx.DebugF("Request", msg, fields...)
		default:
			logx.InfoF("Request", msg, fields...)
		}
	})
}

func isPageView(path string) bool {
	if path == "/" || path == "/recent" {
		return true
	}
	return strings.HasPrefix(path, "/") &&
		!strings.HasPrefix(path, "/api/") &&
		!strings.HasPrefix(path, "/files/") &&
		!strings.HasPrefix(path, "/assets/") &&
		!strings.HasPrefix(path, "/icons/") &&
		path != "/share" &&
		!strings.Contains(path[1:], "/")
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if first := strings.TrimSpace(strings.SplitN(xff, ",", 2)[0]); first != "" {
			return first
		}
	}
	if ip, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return ip
	}
	return r.RemoteAddr
}

func isLogNoise(path string) bool {
	return strings.HasPrefix(path, "/assets/") ||
		strings.HasPrefix(path, "/icons/") ||
		path == "/healthz" ||
		path == "/sw.js" ||
		path == "/manifest.webmanifest" ||
		path == "/favicon.ico"
}

// Healthz is the liveness endpoint; returns 200 OK JSON while running.
func (h *Handler) Healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}
