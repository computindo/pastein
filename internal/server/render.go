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
//
// Markup memakai class shell yang sudah ada di static/style.css
// (page-shell, top-overlay, panel-card, meta-bar, content-display,
// recent-head, history-list/history-item) — server-render, tampilan
// sama dengan halaman statis sebelum rebuild.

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
	BackURL       string // "/recent" bila datang dari recent, selain itu "/"
}

type recentData struct {
	Items []*recentRow
}

type recentRow struct {
	Slug      string
	Type      string
	Title     string
	CreatedAt string // RFC3339
	ExpiresAt string // RFC3339, kosong bila permanen
	Permanent bool
}

const tmplView = `<!doctype html>
<html lang="id"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
<meta name="theme-color" content="#171717">
<title>{{.Title}} — pastein</title>
<link rel="manifest" href="/manifest.webmanifest">
<link rel="icon" href="/static/icons/favicon.ico">
<link rel="stylesheet" href="/static/style.css?v=fix1">
</head><body class="page-shell">
<div class="top-overlay">
    <div class="top-overlay-inner">
        <a href="{{.BackURL}}" class="overlay-btn" aria-label="Kembali" title="Kembali">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m12 19-7-7 7-7"></path><path d="M19 12H5"></path></svg>
        </a>
    </div>
</div>
<main class="page-body">
    <div class="panel-card">
        <div class="meta-bar">
            <div class="meta-left">
                <span>Dibuat: {{.CreatedAt}}</span>
                {{if .Burn}}<span>⚠ burn after read — isi hanya tampil sekali</span>{{end}}
                {{if .ExpiresAtUnix}}<span>Kedaluwarsa dalam <span id="expiry" class="meta-countdown" data-deadline="{{.ExpiresAtUnix}}">—</span></span>{{end}}
            </div>
            <div class="meta-right">
                {{if .IsFile}}
                <a class="btn-secondary" href="{{.FileURL}}" download>Download</a>
                {{else}}
                <button type="button" id="copy" class="btn-secondary">Copy Isi</button>
                {{end}}
            </div>
        </div>
        <div class="content-display">
            {{if .IsFile}}
            <div class="file-display"><div class="file-name">{{.Filename}}</div><div class="file-size">{{.Size}} bytes · {{.Mime}}</div></div>
            {{else}}
            <pre><code id="content">{{.Content}}</code></pre>
            {{end}}
        </div>
    </div>
</main>
<div id="toast-container"></div>
<script>
(function(){
var e=document.getElementById('expiry');
if(e){var dl=parseInt(e.getAttribute('data-deadline'),10)*1000;
var t=function(){var s=Math.floor((dl-Date.now())/1000);
if(s<=0){e.textContent='Kedaluwarsa';clearInterval(iv);return;}
var h=Math.floor(s/3600),m=Math.floor(s%3600/60),x=s%60;
e.textContent=(h?h+'j ':'')+(h||m?m+'m ':'')+x+'s';};
var iv=setInterval(t,1000);t();}
var c=document.getElementById('copy');
if(c){c.addEventListener('click',function(){
navigator.clipboard.writeText(document.getElementById('content').textContent).then(function(){
c.textContent='Tersalin!';setTimeout(function(){c.textContent='Copy Isi';},1500);});
});}
})();
</script>
<script src="/static/sw-register.js?v=fix2"></script>
</body></html>`

const tmplRecent = `<!doctype html>
<html lang="id"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
<meta name="theme-color" content="#171717">
<title>Recent — pastein</title>
<link rel="manifest" href="/manifest.webmanifest">
<link rel="icon" href="/static/icons/favicon.ico">
<link rel="stylesheet" href="/static/style.css?v=fix1">
</head><body class="page-shell">
<div class="top-overlay">
    <div class="top-overlay-inner">
        <a href="/" class="overlay-btn" aria-label="Buat paste baru" title="Buat paste baru">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m12 19-7-7 7-7"></path><path d="M19 12H5"></path></svg>
        </a>
    </div>
</div>
<main class="page-body">
    <div class="recent-head">
        <h2>
            <svg class="head-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8" /><path d="M3 3v5h5" /><path d="M12 7v5l4 2" /></svg>
            Recent Pastes
        </h2>
        <a href="/" class="pill-btn">New Paste</a>
    </div>
    {{if .Items}}
    <div id="recent-list" class="history-list">
        {{range .Items}}
        <div class="history-item" role="link" tabindex="0" data-href="/{{.Slug}}" data-created="{{.CreatedAt}}" data-expires="{{.ExpiresAt}}" data-permanent="{{if .Permanent}}1{{end}}">
            <span class="history-type">{{if eq .Type "file"}}file{{else}}teks{{end}}</span>
            <div class="recent-mid">
                <div class="recent-title">{{.Title}}</div>
                <a class="recent-slug" href="/{{.Slug}}">/{{.Slug}}</a>
                <div class="recent-meta"><span class="r-time"></span><span class="dot">·</span><span class="r-exp"></span></div>
            </div>
            <button type="button" class="pill-btn pill-btn-compact card-delete" data-slug="{{.Slug}}" title="Hapus" aria-label="Hapus /{{.Slug}}">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/></svg>
            </button>
            <a class="pill-btn pill-btn-compact" href="/{{.Slug}}">Open</a>
        </div>
        {{end}}
    </div>
    {{else}}<div class="state-panel"><p>Belum ada paste aktif</p></div>{{end}}
</main>
<div id="toast-container"></div>
<script>
(function(){
function timeAgo(s){var d=new Date(s);if(isNaN(d.getTime()))return '';
var sec=Math.floor((new Date()-d)/1000);
if(sec<60)return 'baru saja';if(sec<3600)return Math.floor(sec/60)+' menit lalu';
if(sec<86400)return Math.floor(sec/3600)+' jam lalu';return Math.floor(sec/86400)+' hari lalu';}
function expiresLabel(el){var p=el.getAttribute('data-permanent'),ex=el.getAttribute('data-expires');
if(p==='1'||!ex)return 'Permanen';
var ms=new Date(ex)-new Date();if(ms<=0)return 'Kedaluwarsa';
var m=Math.floor(ms/60000);if(m<60)return 'Kedaluwarsa dalam '+m+' menit';
var h=Math.floor(m/60);if(h<48)return 'Kedaluwarsa dalam '+h+' jam';
return 'Kedaluwarsa dalam '+Math.floor(h/24)+' hari';}
document.querySelectorAll('.history-item').forEach(function(card){
  var href=card.getAttribute('data-href');
  var t=card.querySelector('.r-time'); if(t) t.textContent=timeAgo(card.getAttribute('data-created'));
  var x=card.querySelector('.r-exp'); if(x) x.textContent=expiresLabel(card);
  card.addEventListener('click',function(ev){
    if(ev.target.closest('button')||ev.target.closest('a'))return;
    location.href=href;
  });
  card.addEventListener('keydown',function(ev){
    if(ev.key==='Enter'&&!ev.target.closest('button')&&!ev.target.closest('a')){location.href=href;}
  });
});
document.querySelectorAll('.card-delete').forEach(function(btn){
  btn.addEventListener('click',function(ev){
    ev.stopPropagation();
    var slug=btn.getAttribute('data-slug');
    if(!confirm('Hapus /'+slug+'?'))return;
    fetch('/api/snippets/'+encodeURIComponent(slug),{method:'DELETE'}).then(function(r){
      if(r.ok||r.status===404){btn.closest('.history-item').remove();}
    });
  });
});
})();
</script>
<script src="/static/sw-register.js?v=fix2"></script>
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
	w.Header().Set("Cache-Control", "no-store")
	tplView.Execute(w, d)
}

// renderRecent mengirim halaman daftar item terbaru.
func renderRecent(w http.ResponseWriter, d recentData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	tplRecent.Execute(w, d)
}

// renderError mengirim halaman error bergaya pastein (latar hitam,
// angka besar abu-abu) dengan status code HTTP yang benar.
func renderError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	tplError.Execute(w, errorData{Code: strconv.Itoa(code), Message: message})
}
