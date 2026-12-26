package web

import (
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"pastein/internal/logx"
	"pastein/public"
)

type manifestEntry struct {
	File string `json:"file"`
}

type viteManifest map[string]manifestEntry

func loadManifest() viteManifest {
	if public.FS == nil {
		return viteManifest{}
	}
	data, err := fs.ReadFile(public.FS, ".vite/manifest.json")
	if err != nil {
		return viteManifest{}
	}
	var m viteManifest
	if err := json.Unmarshal(data, &m); err != nil {
		logx.Warn("Assets", "failed to parse .vite/manifest.json: "+err.Error())
		return viteManifest{}
	}
	return m
}

func (h *Handler) viteCSS(entry string) string {
	if e, ok := h.manifest[entry]; ok && e.File != "" {
		return "/" + strings.TrimPrefix(e.File, "/")
	}
	return ""
}

func (h *Handler) viteJS(entry string) string {
	if e, ok := h.manifest[entry]; ok && e.File != "" {
		return "/" + strings.TrimPrefix(e.File, "/")
	}
	return ""
}

// ServeAssets serves content-hashed Vite build files under /assets/* from public.FS
// with immutable cache headers on 200 OK only (404 responses omit immutable).
func (h *Handler) ServeAssets(w http.ResponseWriter, r *http.Request) {
	rel := strings.TrimPrefix(r.URL.Path, "/assets/")
	servePublicDirFile(w, r, "assets", rel, "", "public, max-age=31536000, immutable")
}

func servePublicDirFile(w http.ResponseWriter, r *http.Request, prefix, rel, contentType, cacheControl string) {
	cleanRel := strings.TrimPrefix(path.Clean("/"+rel), "/")
	if cleanRel == "" || cleanRel == "." {
		http.NotFound(w, r)
		return
	}
	fsPath := prefix + "/" + cleanRel
	if !strings.HasPrefix(fsPath, prefix+"/") {
		http.NotFound(w, r)
		return
	}
	servePublicFile(w, r, fsPath, contentType, cacheControl, nil)
}

func servePublicFile(w http.ResponseWriter, r *http.Request, fsPath, contentType, cacheControl string, extraHeaders map[string]string) {
	if public.FS == nil {
		http.NotFound(w, r)
		return
	}
	cleanPath := path.Clean(strings.TrimPrefix(fsPath, "/"))
	if !fs.ValidPath(cleanPath) || cleanPath == "." {
		http.NotFound(w, r)
		return
	}
	f, err := public.FS.Open(cleanPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}

	var rs io.ReadSeeker
	if seeker, ok := f.(io.ReadSeeker); ok {
		rs = seeker
	} else {
		data, err := io.ReadAll(f)
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		rs = bytes.NewReader(data)
	}

	for k, v := range extraHeaders {
		w.Header().Set(k, v)
	}
	if contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	if cacheControl != "" {
		w.Header().Set("Cache-Control", cacheControl)
	}
	http.ServeContent(w, r, info.Name(), info.ModTime(), rs)
}
