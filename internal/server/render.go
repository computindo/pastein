package server

import (
	"html/template"
	"net/http"
	"strconv"
)

// Template halaman disimpan sebagai const string di sini (bukan file
// .gohtml) agar seluruh rendering termasuk kode Go — linguist menghitung
// .gohtml sebagai bahasa terpisah, const string tetap Go murni.
// Engine tetap html/template (auto-escape).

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
	ExpiresAtUnix int64 // 0 = tanpa expiry
	Burn          bool
}

type recentData struct {
	Items []*recentRow
}

type recentRow struct {
	Slug     string
	Type     string
	Language string
	Filename string
	Created  string
	Size     string
}

const tmplView = `<!doctype html>
<html lang="id"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.Title}} — pastein</title>
<link rel="stylesheet" href="/static/style.css?v=go1">
</head><body class="view-page">
<main class="page">
{{if .IsFile}}
<header class="topbar"><h1 class="fname">{{.Filename}}</h1><a class="btn" href="{{.FileURL}}" download>Download</a></header>
<p class="meta">{{.Mime}} · {{.Size}} bytes · {{.CreatedAt}}</p>
{{else}}
<header class="topbar"><span class="slug">{{.Slug}}</span><span class="lang">{{.Language}}</span><button id="copy" class="btn" type="button">Copy</button></header>
<pre class="content"><code id="content">{{.Content}}</code></pre>
{{end}}
{{if .Burn}}<p class="burn-note">⚠ burn after read — isi hanya tampil sekali</p>{{end}}
{{if .ExpiresAtUnix}}<p class="expiry">Hapus otomatis dalam <span id="expiry" data-deadline="{{.ExpiresAtUnix}}"></span></p>{{end}}
</main>
<script>
(function(){
var e=document.getElementById('expiry');
if(e){var dl=parseInt(e.getAttribute('data-deadline'),10)*1000;
var t=function(){var s=Math.floor((dl-Date.now())/1000);
if(s<=0){e.textContent='exp — halaman akan kadaluarsa';clearInterval(iv);return;}
var h=Math.floor(s/3600),m=Math.floor(s%3600/60),x=s%60;
e.textContent=(h?h+'j ':'')+(h||m?m+'m ':'')+x+'s';};
var iv=setInterval(t,1000);t();}
var c=document.getElementById('copy');
if(c){c.addEventListener('click',function(){navigator.clipboard.writeText(document.getElementById('content').textContent);c.textContent='Tersalin!';setTimeout(function(){c.textContent='Copy';},1500);});}
})();
</script>
</body></html>`

const tmplRecent = `<!doctype html>
<html lang="id"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Recent — pastein</title>
<link rel="stylesheet" href="/static/style.css?v=go1">
</head><body class="recent-page">
<main class="page">
<header class="topbar"><h1>Recent</h1><a class="btn" href="/">Paste baru</a></header>
{{if .Items}}
<table class="recent">
<thead><tr><th>Slug</th><th>Tipe</th><th>Bahasa / Nama</th><th>Ukuran</th><th>Dibuat</th></tr></thead>
<tbody>
{{range .Items}}<tr><td><a href="/{{.Slug}}">{{.Slug}}</a></td><td>{{.Type}}</td><td>{{.Filename}}{{if not .Filename}}{{.Language}}{{end}}</td><td>{{.Size}}</td><td>{{.Created}}</td></tr>
{{end}}</tbody></table>
{{else}}<p class="meta">Belum ada item aktif.</p>{{end}}
</main>
</body></html>`

const tmplError = `<!doctype html>
<html lang="id"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.Code}} — pastein</title>
<style>html,body{background:#000;color:#555;font-family:Arial,sans-serif;height:100%;margin:0}main{height:100%;display:flex;flex-direction:column;align-items:center;justify-content:center;text-align:center;padding:0 24px}h1{font-size:110px;margin:0;line-height:1}p{font-size:15px;max-width:34em}</style>
</head><body><main>
<h1>{{.Code}}</h1><p>{{.Message}}</p>
<p><a href="/" style="color:#38bdf8">← Kembali</a></p>
</main></body></html>`

type errorData struct {
	Code    string
	Message string
}

var (
	tplView   = template.Must(template.New("view").Parse(tmplView))
	tplRecent = template.Must(template.New("recent").Parse(tmplRecent))
	tplError  = template.Must(template.New("error").Parse(tmplError))
)

// renderView mengirim halaman detail snippet (server-rendered).
func renderView(w http.ResponseWriter, d viewData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tplView.Execute(w, d)
}

// renderRecent mengirim halaman daftar item terbaru.
func renderRecent(w http.ResponseWriter, d recentData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tplRecent.Execute(w, d)
}

// renderError mengirim halaman error bergaya pastein (latar hitam,
// angka besar abu-abu) dengan status code HTTP yang benar.
func renderError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	tplError.Execute(w, errorData{Code: strconv.Itoa(code), Message: message})
}
