package web

import (
	"net/http"
	"strings"
)

// ServeSW serves the service worker from root so its scope covers '/'.
func (h *Handler) ServeSW(w http.ResponseWriter, r *http.Request) {
	servePublicFile(w, r, "sw.js", "text/javascript; charset=utf-8", "no-cache", map[string]string{
		"Service-Worker-Allowed": "/",
	})
}

// ServeManifest serves the PWA web app manifest from root.
func (h *Handler) ServeManifest(w http.ResponseWriter, r *http.Request) {
	servePublicFile(w, r, "manifest.webmanifest", "application/manifest+webmanifest", "no-cache", nil)
}

// ServeFavicon serves /favicon.ico from icons/favicon.ico in public.FS.
func (h *Handler) ServeFavicon(w http.ResponseWriter, r *http.Request) {
	servePublicFile(w, r, "icons/favicon.ico", "", "public, max-age=86400", nil)
}

// ServeIcons serves /icons/* files from public.FS.
func (h *Handler) ServeIcons(w http.ResponseWriter, r *http.Request) {
	rel := strings.TrimPrefix(r.URL.Path, "/icons/")
	servePublicDirFile(w, r, "icons", rel, "", "public, max-age=86400")
}
