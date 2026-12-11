package handler

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"pastein/storage"
)

// Kontrak v0.1.0 — burn after read (FIRST DELIVERY WINS) + TTL force 3600s.
// Dibeakukan SEBELUM restructure (ticket 02).

func newTestHandler(t *testing.T) (*Handler, *storage.Storage, http.Handler) {
	t.Helper()
	store := storage.New(t.TempDir())
	h := New(store, "https://p1.example", 52428800, 86400)
	r := chi.NewRouter()
	r.Post("/api/snippets", h.CreateSnippet)
	r.Post("/api/files", h.UploadFile)
	r.Get("/api/snippets/{slug}", h.GetSnippet)
	r.Get("/files/{slug}/{filename}", h.ServeFile)
	r.Get("/api/recent", h.GetRecentAPI)
	return h, store, r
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
	_, store, mux := newTestHandler(t)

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
	if _, err := store.Get(resp.Slug); err != nil {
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
	var items []storage.Item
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
