package web

import (
	"html/template"
	"net/http"
	"strconv"

	"pastein/internal/logx"
	"pastein/templates"
)

type viewData struct {
	Slug          string
	Title         string
	IsFile        bool
	Filename      string
	Mime          string
	Size          int64
	FileURL       string
	Language      string
	Content       string
	CreatedAt     string
	ExpiresAtUnix int64
	Burn          bool
	BackURL       string
}

type recentData struct {
	Items []*recentRow
}

type recentRow struct {
	Slug      string
	Type      string
	Title     string
	CreatedAt string
	ExpiresAt string
	Permanent bool
}

type errorData struct {
	Code    string
	Message string
}

func (h *Handler) parseTemplates() {
	funcMap := template.FuncMap{
		"viteCSS": h.viteCSS,
		"viteJS":  h.viteJS,
	}
	parsePage := func(page string) *template.Template {
		return template.Must(
			template.New("base").Funcs(funcMap).ParseFS(
				templates.Files,
				"layouts/base.html",
				"pages/"+page,
			),
		)
	}
	h.tmplHome = parsePage("home.html")
	h.tmplView = parsePage("view.html")
	h.tmplRecent = parsePage("recent.html")
	h.tmplError = template.Must(
		template.New("error").Funcs(funcMap).ParseFS(
			templates.Files,
			"pages/error.html",
		),
	)
}

// ServeHome renders the home page (paste/upload composer).
func (h *Handler) ServeHome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	if err := h.tmplHome.ExecuteTemplate(w, "base", nil); err != nil {
		logx.Error("Render", "home template error: "+err.Error())
	}
}

func (h *Handler) renderView(w http.ResponseWriter, d viewData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := h.tmplView.ExecuteTemplate(w, "base", d); err != nil {
		logx.Error("Render", "view template error: "+err.Error())
	}
}

func (h *Handler) renderRecent(w http.ResponseWriter, d recentData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := h.tmplRecent.ExecuteTemplate(w, "base", d); err != nil {
		logx.Error("Render", "recent template error: "+err.Error())
	}
}

func (h *Handler) renderError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	if err := h.tmplError.ExecuteTemplate(w, "error", errorData{
		Code:    strconv.Itoa(code),
		Message: message,
	}); err != nil {
		logx.Error("Render", "error template error: "+err.Error())
	}
}
