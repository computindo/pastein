package web

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"pastein/internal/logx"
	"pastein/internal/store"
)

// ServeShareRedirect redirects GET /share to / with 303 See Other so direct
// navigation does not fall through to /{slug}.
func (h *Handler) ServeShareRedirect(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-cache")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Share handles Web Share Target POST /share multipart submissions (files or text/url).
func (h *Handler) Share(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, int64(h.maxUpload))
	defer func() {
		if r.MultipartForm != nil {
			r.MultipartForm.RemoveAll()
		}
	}()
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			h.renderError(w, http.StatusRequestEntityTooLarge, "Ukuran upload melebihi batas.")
			return
		}
		h.renderError(w, http.StatusBadRequest, "Permintaan share tidak valid.")
		return
	}

	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		files = r.MultipartForm.File["file"]
	}

	if len(files) > 0 {
		slugs := make([]string, 0, len(files))
		for _, fh := range files {
			item, err := h.saveFileHeader(fh, h.defaultExpiry, false)
			if err != nil {
				logx.ErrorF("Share", "failed to save shared file: "+err.Error(),
					fmt.Sprintf("ip=%s", clientIP(r)))
				h.renderError(w, http.StatusInternalServerError, "Gagal menyimpan file yang dibagikan.")
				return
			}
			logx.InfoF("Create", "file shared",
				fmt.Sprintf("ip=%s", clientIP(r)),
				fmt.Sprintf("slug=%s", item.Slug),
				fmt.Sprintf("size=%d", item.FileSize),
				fmt.Sprintf("ttl=%s", ttlLabel(h.defaultExpiry, item.Permanent)),
			)
			logx.DebugF("Create", "file detail",
				fmt.Sprintf("slug=%s", item.Slug),
				fmt.Sprintf("filename=%s", item.Filename),
			)
			slugs = append(slugs, item.Slug)
		}

		if len(slugs) == 1 {
			http.Redirect(w, r, "/"+slugs[0], http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/recent", http.StatusSeeOther)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	text := strings.TrimSpace(r.FormValue("text"))
	rawURL := strings.TrimSpace(r.FormValue("url"))

	var parts []string
	if title != "" {
		parts = append(parts, title)
	}
	if text != "" && text != title {
		parts = append(parts, text)
	}
	if rawURL != "" && rawURL != title && rawURL != text && !strings.Contains(text, rawURL) {
		parts = append(parts, rawURL)
	}

	content := strings.Join(parts, "\n")
	if content == "" {
		h.renderError(w, http.StatusBadRequest, "Tidak ada teks atau file untuk dibagikan.")
		return
	}

	slug, err := h.uniqueSlug()
	if err != nil {
		h.renderError(w, http.StatusInternalServerError, "Gagal membuat slug.")
		return
	}

	permanent := h.defaultExpiry == 0
	var expiresAt string
	if !permanent {
		t := time.Now().Add(time.Duration(h.defaultExpiry) * time.Second)
		expiresAt = t.Format(time.RFC3339)
	}

	now := time.Now().Format(time.RFC3339)
	item := &store.Item{
		Slug:      slug,
		Type:      "text",
		Content:   content,
		Language:  "plaintext",
		Permanent: permanent,
		Burn:      false,
		CreatedAt: now,
		ExpiresAt: expiresAt,
	}
	if err := h.store.Save(item); err != nil {
		h.renderError(w, http.StatusInternalServerError, "Gagal menyimpan teks yang dibagikan.")
		return
	}

	logx.InfoF("Create", "text shared",
		fmt.Sprintf("ip=%s", clientIP(r)),
		fmt.Sprintf("slug=%s", slug),
		fmt.Sprintf("words=%d", len(strings.Fields(content))),
		fmt.Sprintf("ttl=%s", ttlLabel(h.defaultExpiry, permanent)),
	)

	http.Redirect(w, r, "/"+slug, http.StatusSeeOther)
}
