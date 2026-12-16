package server

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"pastein/internal/logx"
	"pastein/internal/store"
)

// Kontrak v0.1.0 — burn after read (FIRST DELIVERY WINS) + TTL force 3600s.
// Dibeakukan SEBELUM restructure (ticket 02).

func newTestHandler(t *testing.T) (*Handler, *store.Storage, http.Handler) {
	t.Helper()
	st := store.New(t.TempDir())
	h := New(st, "https://p1.example", 52428800, 86400)
	return h, st, h.Router()
}

func postJSON(t *testing.T, mux http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("POST", "/api/snippets", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

func decodeSnippetResp(t *testing.T, body []byte) SnippetResponse {
	t.Helper()
	var resp SnippetResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatalf("decode response: %v (body=%s)", err, body)
	}
	return resp
}

func TestHealthz(t *testing.T) {
	_, _, mux := newTestHandler(t)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/healthz", nil))
	if w.Code != 200 {
		t.Fatalf("healthz: want 200, got %d", w.Code)
	}
	if strings.TrimSpace(w.Body.String()) != `{"status":"ok"}` {
		t.Fatalf("healthz body salah: %s", w.Body.String())
	}
}

func TestCreateSnippetBurnForcesTTL3600(t *testing.T) {
	_, _, mux := newTestHandler(t)
	w := postJSON(t, mux, `{"content":"x","language":"plaintext","expires_in":86400,"burn":true}`)
	if w.Code != 200 {
		t.Fatalf("create: status=%d body=%s", w.Code, w.Body.String())
	}
	resp := decodeSnippetResp(t, w.Body.Bytes())
	if !resp.Burn {
		t.Fatal("resp.Burn harus true")
	}
	if resp.ExpiresAt == nil {
		t.Fatal("expires_at nil walau burn")
	}
	delta := time.Until(*resp.ExpiresAt)
	if delta < 3595*time.Second || delta > 3605*time.Second {
		t.Fatalf("TTL harus dipaksa 3600s, got %v", delta)
	}
}

func TestBurnTextFirstDeliveryWins(t *testing.T) {
	_, _, mux := newTestHandler(t)
	w := postJSON(t, mux, `{"content":"rahasia","language":"plaintext","expires_in":3600,"burn":true}`)
	resp := decodeSnippetResp(t, w.Body.Bytes())

	// baca-1: 200 + content utuh
	req := httptest.NewRequest("GET", "/api/snippets/"+resp.Slug, nil)
	w1 := httptest.NewRecorder()
	mux.ServeHTTP(w1, req)
	if w1.Code != 200 {
		t.Fatalf("baca-1: status=%d body=%s", w1.Code, w1.Body.String())
	}
	var data map[string]interface{}
	json.Unmarshal(w1.Body.Bytes(), &data)
	if data["content"] != "rahasia" {
		t.Fatalf("baca-1 content salah: %v", data["content"])
	}

	// baca-2: 410 {"error":"burned"}
	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, httptest.NewRequest("GET", "/api/snippets/"+resp.Slug, nil))
	if w2.Code != http.StatusGone {
		t.Fatalf("baca-2: want 410, got %d", w2.Code)
	}
	if strings.TrimSpace(w2.Body.String()) != `{"error":"burned"}` {
		t.Fatalf("baca-2 body salah: %s", w2.Body.String())
	}
}

func TestBurnFileFirstDeliveryWins(t *testing.T) {
	_, st, mux := newTestHandler(t)

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	mw.WriteField("expires_in", "3600")
	mw.WriteField("burn", "1")
	fw, _ := mw.CreateFormFile("file", "secret.txt")
	fw.Write([]byte("isi file rahasia"))
	mw.Close()

	req := httptest.NewRequest("POST", "/api/files", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("upload: status=%d body=%s", w.Code, w.Body.String())
	}
	resp := decodeSnippetResp(t, w.Body.Bytes())
	if resp.Type != "file" {
		t.Fatalf("want type file, got %s", resp.Type)
	}

	fileURL := "/files/" + resp.Slug + "/secret.txt"
	w1 := httptest.NewRecorder()
	mux.ServeHTTP(w1, httptest.NewRequest("GET", fileURL, nil))
	if w1.Code != 200 || w1.Body.String() != "isi file rahasia" {
		t.Fatalf("baca-1 file: status=%d body=%q", w1.Code, w1.Body.String())
	}

	// marker Burned sudah ditulis; metadata di-keep
	if _, err := st.Get(resp.Slug); err != nil {
		t.Fatalf("metadata file harus di-keep setelah burn: %v", err)
	}

	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, httptest.NewRequest("GET", fileURL, nil))
	if w2.Code != http.StatusNotFound {
		t.Fatalf("baca-2 file: want 404, got %d", w2.Code)
	}
}

func TestExpiredSnippetGone(t *testing.T) {
	_, _, mux := newTestHandler(t)
	w := postJSON(t, mux, `{"content":"x","language":"plaintext","expires_in":-1}`)
	resp := decodeSnippetResp(t, w.Body.Bytes())
	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, httptest.NewRequest("GET", "/api/snippets/"+resp.Slug, nil))
	if w2.Code != http.StatusGone {
		t.Fatalf("expired: want 410, got %d", w2.Code)
	}
	if strings.TrimSpace(w2.Body.String()) != `{"error":"expired"}` {
		t.Fatalf("expired body salah: %s", w2.Body.String())
	}
}

func TestUnknownSlugNotFound(t *testing.T) {
	_, _, mux := newTestHandler(t)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/snippets/nonexist00", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", w.Code)
	}
}

func TestRecentAPISkipsBurned(t *testing.T) {
	_, _, mux := newTestHandler(t)
	postJSON(t, mux, `{"content":"keep","language":"plaintext","expires_in":3600}`)
	w := postJSON(t, mux, `{"content":"gone","language":"plaintext","expires_in":3600,"burn":true}`)
	burned := decodeSnippetResp(t, w.Body.Bytes())
	// konsumsi baca-1 → burned
	mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/snippets/"+burned.Slug, nil))

	wr := httptest.NewRecorder()
	mux.ServeHTTP(wr, httptest.NewRequest("GET", "/api/recent", nil))
	if wr.Code != 200 {
		t.Fatalf("recent: status=%d", wr.Code)
	}
	var items []store.Item
	if err := json.Unmarshal(wr.Body.Bytes(), &items); err != nil {
		t.Fatalf("decode recent: %v (body=%s)", err, wr.Body.String())
	}
	for _, it := range items {
		if it.Slug == burned.Slug {
			t.Fatal("item burned tidak boleh tampil di /api/recent")
		}
	}
	if len(items) != 1 || items[0].Content != "keep" {
		t.Fatalf("recent harus cuma 1 item non-burned, got %+v", items)
	}
}

// ---- server-render (ticket 04) ----

func TestServeViewPageBurn(t *testing.T) {
	_, _, mux := newTestHandler(t)
	w := postJSON(t, mux, `{"content":"halaman rahasia","language":"plaintext","expires_in":3600,"burn":true}`)
	resp := decodeSnippetResp(t, w.Body.Bytes())

	// baca-1 via halaman: 200 + konten ter-render + marker burn sudah ditulis
	w1 := httptest.NewRecorder()
	mux.ServeHTTP(w1, httptest.NewRequest("GET", "/"+resp.Slug, nil))
	if w1.Code != 200 {
		t.Fatalf("view baca-1: status=%d", w1.Code)
	}
	if !strings.Contains(w1.Body.String(), "halaman rahasia") {
		t.Fatal("konten tidak ter-render di halaman view")
	}

	// baca-2 via halaman: 410 error page burned
	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, httptest.NewRequest("GET", "/"+resp.Slug, nil))
	if w2.Code != http.StatusGone {
		t.Fatalf("view baca-2: want 410, got %d", w2.Code)
	}
	if !strings.Contains(w2.Body.String(), "410") {
		t.Fatal("error page tidak menampilkan kode 410")
	}

	// API baca berikutnya juga 410 (first delivery terjadi di halaman)
	w3 := httptest.NewRecorder()
	mux.ServeHTTP(w3, httptest.NewRequest("GET", "/api/snippets/"+resp.Slug, nil))
	if w3.Code != http.StatusGone {
		t.Fatalf("api baca-2: want 410, got %d", w3.Code)
	}
}

func TestRecentPageRender(t *testing.T) {
	_, _, mux := newTestHandler(t)
	postJSON(t, mux, `{"content":"tampak","language":"go","expires_in":3600}`)

	wr := httptest.NewRecorder()
	mux.ServeHTTP(wr, httptest.NewRequest("GET", "/recent", nil))
	if wr.Code != 200 {
		t.Fatalf("recent page: status=%d", wr.Code)
	}
	if !strings.Contains(wr.Body.String(), "Recent") {
		t.Fatal("halaman recent tidak ter-render")
	}
	if !strings.Contains(wr.Body.String(), "history-item") {
		t.Fatal("recent page harus render card .history-item")
	}
}

func TestErrorPage404(t *testing.T) {
	_, _, mux := newTestHandler(t)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/nonexist00", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "404") {
		t.Fatal("error page tidak menampilkan kode 404")
	}
}

func TestServeViewBackURL(t *testing.T) {
	_, _, mux := newTestHandler(t)
	w := postJSON(t, mux, `{"content":"isi","language":"plaintext","expires_in":3600}`)
	resp := decodeSnippetResp(t, w.Body.Bytes())

	req := httptest.NewRequest("GET", "/"+resp.Slug, nil)
	req.Header.Set("Referer", "https://p1.naufalisme.my.id/recent")
	w1 := httptest.NewRecorder()
	mux.ServeHTTP(w1, req)
	if !strings.Contains(w1.Body.String(), `href="/recent"`) {
		t.Fatal("back button harus menunjuk /recent saat datang dari recent")
	}

	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, httptest.NewRequest("GET", "/"+resp.Slug, nil))
	if !strings.Contains(w2.Body.String(), `href="/recent"`) {
		t.Fatal("back button harus tetap /recent walau tanpa referer (link dibuka langsung)")
	}
}

func TestDeleteSnippet(t *testing.T) {
	_, st, mux := newTestHandler(t)
	w := postJSON(t, mux, `{"content":"hapus aku","language":"plaintext","expires_in":0}`)
	resp := decodeSnippetResp(t, w.Body.Bytes())

	w1 := httptest.NewRecorder()
	mux.ServeHTTP(w1, httptest.NewRequest("DELETE", "/api/snippets/"+resp.Slug, nil))
	if w1.Code != http.StatusNoContent {
		t.Fatalf("delete: want 204, got %d body=%s", w1.Code, w1.Body.String())
	}
	if _, err := st.Get(resp.Slug); err == nil {
		t.Fatal("item masih ada di store setelah DELETE")
	}

	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, httptest.NewRequest("GET", "/api/snippets/"+resp.Slug, nil))
	if w2.Code != http.StatusNotFound {
		t.Fatalf("get setelah delete: want 404, got %d", w2.Code)
	}

	w3 := httptest.NewRecorder()
	mux.ServeHTTP(w3, httptest.NewRequest("DELETE", "/api/snippets/"+resp.Slug, nil))
	if w3.Code != http.StatusNotFound {
		t.Fatalf("delete kedua: want 404, got %d", w3.Code)
	}
}

func TestRequestLogFiltersNoise(t *testing.T) {
	// Spec 16-12-26 (pastein-request-fields): noise dan page view sukses
	// turun ke level Debug — hilang pada level info default, muncul
	// lengkap ber-field pada level debug. Assertion lama yang menuntut
	// GET /recent tercatat di level info dibalik sesuai spesifikasi baru.
	_, _, mux := newTestHandler(t)
	serveCapture := func() string {
		old := os.Stdout
		r, pw, _ := os.Pipe()
		os.Stdout = pw
		mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/healthz", nil))
		mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/sw.js", nil))
		mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/recent", nil))
		pw.Close()
		os.Stdout = old
		out, _ := io.ReadAll(r)
		return string(out)
	}

	if !logx.SetLevel("info") {
		t.Fatal("SetLevel(info) harus sukses")
	}
	defer logx.SetLevel("info")
	s := serveCapture()
	if strings.Contains(s, "GET /healthz") || strings.Contains(s, "GET /sw.js") {
		t.Fatalf("noise request tidak boleh di-log pada level info: %q", s)
	}
	if strings.Contains(s, "GET /recent") {
		t.Fatalf("page view sukses sekarang level Debug, tidak boleh muncul di info: %q", s)
	}

	if !logx.SetLevel("debug") {
		t.Fatal("SetLevel(debug) harus sukses")
	}
	s = serveCapture()
	for _, want := range []string{"GET /healthz", "GET /sw.js", "GET /recent", "route=/recent", "status=200", "ip=192.0.2.1"} {
		if !strings.Contains(s, want) {
			t.Fatalf("log level debug kurang %q: %q", want, s)
		}
	}
}

func TestGetSnippetBurnLogs(t *testing.T) {
	_, _, mux := newTestHandler(t)
	w := postJSON(t, mux, `{"content":"rahasia","language":"plaintext","expires_in":3600,"burn":true}`)
	resp := decodeSnippetResp(t, w.Body.Bytes())

	old := os.Stdout
	r, pw, _ := os.Pipe()
	os.Stdout = pw
	mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/api/snippets/"+resp.Slug, nil))
	pw.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)

	if !strings.Contains(string(out), "burned on first serve") {
		t.Fatalf("log Burn tidak muncul di stdout: %q", string(out))
	}
	if !strings.Contains(string(out), resp.Slug) {
		t.Fatalf("log Burn tidak memuat slug %s: %q", resp.Slug, string(out))
	}
}
