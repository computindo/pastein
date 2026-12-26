package web_test

import (
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"pastein/internal/logx"
	"pastein/internal/store"
	"pastein/internal/web"
	"pastein/public"
)

func newTestHandler(t *testing.T) (*web.Handler, *store.Storage, http.Handler) {
	t.Helper()
	return newTestHandlerWithMaxUpload(t, 52428800, 86400)
}

func newTestHandlerWithMaxUpload(t *testing.T, maxUpload, defaultExpiry int) (*web.Handler, *store.Storage, http.Handler) {
	t.Helper()
	st := store.New(t.TempDir())
	h := web.New(st, "https://p1.example", maxUpload, defaultExpiry)
	return h, st, h.Router()
}

func postJSON(t *testing.T, mux http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/snippets", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

func postMultipart(t *testing.T, mux http.Handler, target string, fields map[string]string, files []multipartFile) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatalf("write field %s: %v", k, err)
		}
	}
	for _, f := range files {
		fw, err := mw.CreateFormFile(f.field, f.name)
		if err != nil {
			t.Fatalf("create form file %s: %v", f.name, err)
		}
		if _, err := fw.Write(f.data); err != nil {
			t.Fatalf("write form file %s: %v", f.name, err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, target, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

type multipartFile struct {
	field string
	name  string
	data  []byte
}

func decodeSnippetResp(t *testing.T, body []byte) web.SnippetResponse {
	t.Helper()
	var resp web.SnippetResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatalf("decode response: %v (body=%s)", err, body)
	}
	return resp
}

func TestHealthz(t *testing.T) {
	_, _, mux := newTestHandler(t)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("healthz: want 200, got %d", w.Code)
	}
	if strings.TrimSpace(w.Body.String()) != `{"status":"ok"}` {
		t.Fatalf("healthz body mismatch: %s", w.Body.String())
	}
}

func TestCreateSnippetBurnForcesPermanentOptionB(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{
			name: "expires_in_3600_overridden",
			body: `{"content":"x","language":"plaintext","expires_in":3600,"burn":true}`,
		},
		{
			name: "expires_in_86400_overridden",
			body: `{"content":"y","language":"plaintext","expires_in":86400,"burn":true}`,
		},
		{
			name: "expires_in_0",
			body: `{"content":"z","language":"plaintext","expires_in":0,"burn":true}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, st, mux := newTestHandler(t)
			w := postJSON(t, mux, tc.body)
			if w.Code != http.StatusOK {
				t.Fatalf("create: status=%d body=%s", w.Code, w.Body.String())
			}
			resp := decodeSnippetResp(t, w.Body.Bytes())
			if !resp.Burn {
				t.Fatal("resp.Burn must be true")
			}
			if resp.ExpiresAt != nil {
				t.Fatalf("burn Option B must return nil expires_at, got %v", *resp.ExpiresAt)
			}

			item, err := st.Get(resp.Slug)
			if err != nil {
				t.Fatalf("store.Get(%s): %v", resp.Slug, err)
			}
			if !item.Permanent {
				t.Fatal("stored item.Permanent must be true when burn=true")
			}
			if item.ExpiresAt != "" {
				t.Fatalf("stored item.ExpiresAt must be empty when burn=true, got %q", item.ExpiresAt)
			}
		})
	}
}

func TestBurnTextFirstDeliveryWinsAndScrubsDisk(t *testing.T) {
	_, st, mux := newTestHandler(t)
	w := postJSON(t, mux, `{"content":"rahasia","language":"plaintext","expires_in":3600,"burn":true}`)
	if w.Code != http.StatusOK {
		t.Fatalf("create: status=%d body=%s", w.Code, w.Body.String())
	}
	resp := decodeSnippetResp(t, w.Body.Bytes())

	// First read: 200 with full content
	w1 := httptest.NewRecorder()
	mux.ServeHTTP(w1, httptest.NewRequest(http.MethodGet, "/api/snippets/"+resp.Slug, nil))
	if w1.Code != http.StatusOK {
		t.Fatalf("first read: status=%d body=%s", w1.Code, w1.Body.String())
	}
	var data map[string]interface{}
	if err := json.Unmarshal(w1.Body.Bytes(), &data); err != nil {
		t.Fatalf("decode first read: %v", err)
	}
	if data["content"] != "rahasia" {
		t.Fatalf("first read content mismatch: %v", data["content"])
	}
	if data["permanent"] != true {
		t.Fatalf("first read permanent mismatch: %v", data["permanent"])
	}
	if _, hasExp := data["expires_at"]; hasExp {
		t.Fatalf("first read burn item must not expose expires_at: %v", data["expires_at"])
	}

	// Underlying store must be scrubbed immediately after first read
	scrubbed, err := st.Get(resp.Slug)
	if err != nil {
		t.Fatalf("store.Get after burn: %v", err)
	}
	if !scrubbed.Burned {
		t.Fatal("stored item.Burned must be true after first read")
	}
	if scrubbed.Content != "" {
		t.Fatalf("stored item.Content must be scrubbed to empty string, got %q", scrubbed.Content)
	}

	// Second read: 410 {"error":"burned"}
	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, httptest.NewRequest(http.MethodGet, "/api/snippets/"+resp.Slug, nil))
	if w2.Code != http.StatusGone {
		t.Fatalf("second read: want 410, got %d", w2.Code)
	}
	if strings.TrimSpace(w2.Body.String()) != `{"error":"burned"}` {
		t.Fatalf("second read body mismatch: %s", w2.Body.String())
	}
}

func TestBurnFileOptionBFirstDownloadWinsAndDeletesDisk(t *testing.T) {
	cases := []struct {
		name      string
		burnValue string
		expiresIn string
	}{
		{name: "burn_1_with_3600", burnValue: "1", expiresIn: "3600"},
		{name: "burn_true_with_86400", burnValue: "true", expiresIn: "86400"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, st, mux := newTestHandler(t)

			w := postMultipart(t, mux, "/api/files", map[string]string{
				"expires_in": tc.expiresIn,
				"burn":       tc.burnValue,
			}, []multipartFile{
				{field: "file", name: "secret.txt", data: []byte("isi file rahasia")},
			})
			if w.Code != http.StatusOK {
				t.Fatalf("upload: status=%d body=%s", w.Code, w.Body.String())
			}
			resp := decodeSnippetResp(t, w.Body.Bytes())
			if resp.Type != "file" {
				t.Fatalf("want type file, got %s", resp.Type)
			}
			if !resp.Burn {
				t.Fatal("resp.Burn must be true")
			}
			if resp.ExpiresAt != nil {
				t.Fatalf("burn file Option B must return nil expires_at, got %v", *resp.ExpiresAt)
			}

			before, err := st.Get(resp.Slug)
			if err != nil {
				t.Fatalf("store.Get before serve: %v", err)
			}
			if !before.Permanent || before.ExpiresAt != "" {
				t.Fatalf("burn file must force Permanent=true and ExpiresAt=\"\", got permanent=%v expires_at=%q", before.Permanent, before.ExpiresAt)
			}
			savedPath := before.FilePath
			if savedPath == "" {
				t.Fatal("saved FilePath must not be empty before download")
			}
			if _, err := os.Stat(savedPath); err != nil {
				t.Fatalf("uploaded file must exist on disk before download: %v", err)
			}

			// Viewing the HTML wrapper page MUST NOT burn the file.
			wv := httptest.NewRecorder()
			mux.ServeHTTP(wv, httptest.NewRequest(http.MethodGet, "/"+resp.Slug, nil))
			if wv.Code != http.StatusOK {
				t.Fatalf("GET /%s: want 200, got %d", resp.Slug, wv.Code)
			}
			if !strings.Contains(wv.Body.String(), "secret.txt") {
				t.Fatal("view page must display filename")
			}
			stillAlive, err := st.Get(resp.Slug)
			if err != nil || stillAlive.Burned || stillAlive.FilePath == "" {
				t.Fatalf("GET /%s must NOT burn file item (err=%v, item=%+v)", resp.Slug, err, stillAlive)
			}

			// First GET /files/{slug}/{filename}: 200 + bytes + deletes file from disk
			fileURL := "/files/" + resp.Slug + "/secret.txt"
			w1 := httptest.NewRecorder()
			mux.ServeHTTP(w1, httptest.NewRequest(http.MethodGet, fileURL, nil))
			if w1.Code != http.StatusOK || w1.Body.String() != "isi file rahasia" {
				t.Fatalf("first download: status=%d body=%q", w1.Code, w1.Body.String())
			}

			if _, err := os.Stat(savedPath); !os.IsNotExist(err) {
				t.Fatalf("uploaded file must be deleted from disk after first download (stat err=%v)", err)
			}

			after, err := st.Get(resp.Slug)
			if err != nil {
				t.Fatalf("file metadata must be kept after burn: %v", err)
			}
			if !after.Burned || after.FilePath != "" {
				t.Fatalf("after burn file must have Burned=true and FilePath=\"\", got %+v", after)
			}

			// Second GET /files/{slug}/{filename}: 404
			w2 := httptest.NewRecorder()
			mux.ServeHTTP(w2, httptest.NewRequest(http.MethodGet, fileURL, nil))
			if w2.Code != http.StatusNotFound {
				t.Fatalf("second download: want 404, got %d", w2.Code)
			}
		})
	}
}

func TestUploadFileValidationAndOversized(t *testing.T) {
	_, _, mux := newTestHandlerWithMaxUpload(t, 512, 3600)

	// Missing file -> 400
	wBad := postMultipart(t, mux, "/api/files", map[string]string{"expires_in": "60"}, nil)
	if wBad.Code != http.StatusBadRequest {
		t.Fatalf("missing file: want 400, got %d", wBad.Code)
	}

	// Oversized file -> 413
	wBig := postMultipart(t, mux, "/api/files", nil, []multipartFile{
		{field: "file", name: "big.bin", data: bytes.Repeat([]byte("A"), 1024)},
	})
	if wBig.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized upload: want 413, got %d", wBig.Code)
	}
}

func TestExpiredSnippetGone(t *testing.T) {
	_, _, mux := newTestHandler(t)
	w := postJSON(t, mux, `{"content":"x","language":"plaintext","expires_in":-1}`)
	if w.Code != http.StatusOK {
		t.Fatalf("create: status=%d", w.Code)
	}
	resp := decodeSnippetResp(t, w.Body.Bytes())

	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, httptest.NewRequest(http.MethodGet, "/api/snippets/"+resp.Slug, nil))
	if w2.Code != http.StatusGone {
		t.Fatalf("expired API: want 410, got %d", w2.Code)
	}
	if strings.TrimSpace(w2.Body.String()) != `{"error":"expired"}` {
		t.Fatalf("expired API body mismatch: %s", w2.Body.String())
	}

	w3 := httptest.NewRecorder()
	mux.ServeHTTP(w3, httptest.NewRequest(http.MethodGet, "/"+resp.Slug, nil))
	if w3.Code != http.StatusGone {
		t.Fatalf("expired view: want 410, got %d", w3.Code)
	}
	if cc := w3.Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("expired error page Cache-Control: want no-store, got %q", cc)
	}
}

func TestUnknownSlugNotFound(t *testing.T) {
	_, _, mux := newTestHandler(t)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/snippets/nonexist00", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", w.Code)
	}
}

func TestRecentAPISkipsBurned(t *testing.T) {
	_, st, mux := newTestHandler(t)
	postJSON(t, mux, `{"content":"keep","language":"plaintext","expires_in":3600}`)
	w := postJSON(t, mux, `{"content":"gone","language":"plaintext","expires_in":3600,"burn":true}`)
	burned := decodeSnippetResp(t, w.Body.Bytes())
	// Consume first read -> burned
	mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/snippets/"+burned.Slug, nil))

	recentStore, err := st.ListRecent()
	if err != nil {
		t.Fatalf("store.ListRecent: %v", err)
	}
	for _, it := range recentStore {
		if it.Slug == burned.Slug {
			t.Fatal("burned item must not appear in store.ListRecent")
		}
	}

	wr := httptest.NewRecorder()
	mux.ServeHTTP(wr, httptest.NewRequest(http.MethodGet, "/api/recent", nil))
	if wr.Code != http.StatusOK {
		t.Fatalf("recent: status=%d", wr.Code)
	}
	var items []store.Item
	if err := json.Unmarshal(wr.Body.Bytes(), &items); err != nil {
		t.Fatalf("decode recent: %v (body=%s)", err, wr.Body.String())
	}
	for _, it := range items {
		if it.Slug == burned.Slug {
			t.Fatal("burned item must not appear in /api/recent")
		}
	}
	if len(items) != 1 || items[0].Content != "keep" {
		t.Fatalf("recent must contain only 1 non-burned item, got %+v", items)
	}
}

func TestServeViewPageBurn(t *testing.T) {
	_, st, mux := newTestHandler(t)
	w := postJSON(t, mux, `{"content":"halaman rahasia","language":"plaintext","expires_in":3600,"burn":true}`)
	resp := decodeSnippetResp(t, w.Body.Bytes())

	// First read via HTML page: 200 + content rendered + burn marker written + content scrubbed
	w1 := httptest.NewRecorder()
	mux.ServeHTTP(w1, httptest.NewRequest(http.MethodGet, "/"+resp.Slug, nil))
	if w1.Code != http.StatusOK {
		t.Fatalf("view first read: status=%d", w1.Code)
	}
	if cc := w1.Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("view Cache-Control: want no-store, got %q", cc)
	}
	if !strings.Contains(w1.Body.String(), "halaman rahasia") {
		t.Fatal("content was not rendered on view page")
	}

	scrubbed, err := st.Get(resp.Slug)
	if err != nil {
		t.Fatalf("store.Get after page burn: %v", err)
	}
	if !scrubbed.Burned || scrubbed.Content != "" {
		t.Fatalf("expected Burned=true and Content=\"\" after page view, got %+v", scrubbed)
	}

	// Second read via HTML page: 410 error page
	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, httptest.NewRequest(http.MethodGet, "/"+resp.Slug, nil))
	if w2.Code != http.StatusGone {
		t.Fatalf("view second read: want 410, got %d", w2.Code)
	}
	if !strings.Contains(w2.Body.String(), "410") {
		t.Fatal("error page did not display 410")
	}

	// Subsequent API read also returns 410
	w3 := httptest.NewRecorder()
	mux.ServeHTTP(w3, httptest.NewRequest(http.MethodGet, "/api/snippets/"+resp.Slug, nil))
	if w3.Code != http.StatusGone {
		t.Fatalf("api second read: want 410, got %d", w3.Code)
	}
}

func TestRecentPageRender(t *testing.T) {
	_, _, mux := newTestHandler(t)
	postJSON(t, mux, `{"content":"tampak","language":"go","expires_in":3600}`)

	wr := httptest.NewRecorder()
	mux.ServeHTTP(wr, httptest.NewRequest(http.MethodGet, "/recent", nil))
	if wr.Code != http.StatusOK {
		t.Fatalf("recent page: status=%d", wr.Code)
	}
	if cc := wr.Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("recent Cache-Control: want no-store, got %q", cc)
	}
	if !strings.Contains(wr.Body.String(), "Recent") {
		t.Fatal("recent page not rendered")
	}
	if !strings.Contains(wr.Body.String(), "history-item") {
		t.Fatal("recent page must render .history-item card")
	}
}

func TestErrorPage404(t *testing.T) {
	_, _, mux := newTestHandler(t)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/nonexist00", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", w.Code)
	}
	if cc := w.Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("404 Cache-Control: want no-store, got %q", cc)
	}
	if !strings.Contains(w.Body.String(), "404") {
		t.Fatal("error page did not display 404")
	}
}

func TestServeViewBackURL(t *testing.T) {
	_, _, mux := newTestHandler(t)
	w := postJSON(t, mux, `{"content":"isi","language":"plaintext","expires_in":3600}`)
	resp := decodeSnippetResp(t, w.Body.Bytes())

	req := httptest.NewRequest(http.MethodGet, "/"+resp.Slug, nil)
	req.Header.Set("Referer", "https://p1.example/recent")
	w1 := httptest.NewRecorder()
	mux.ServeHTTP(w1, req)
	if !strings.Contains(w1.Body.String(), `href="/recent"`) {
		t.Fatal("back button must point to /recent when coming from recent")
	}

	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, httptest.NewRequest(http.MethodGet, "/"+resp.Slug, nil))
	if !strings.Contains(w2.Body.String(), `href="/recent"`) {
		t.Fatal("back button must still point to /recent without referer")
	}
}

func TestDeleteSnippetAndFileCleanup(t *testing.T) {
	_, st, mux := newTestHandler(t)
	w := postJSON(t, mux, `{"content":"hapus aku","language":"plaintext","expires_in":0}`)
	resp := decodeSnippetResp(t, w.Body.Bytes())

	w1 := httptest.NewRecorder()
	mux.ServeHTTP(w1, httptest.NewRequest(http.MethodDelete, "/api/snippets/"+resp.Slug, nil))
	if w1.Code != http.StatusNoContent {
		t.Fatalf("delete: want 204, got %d body=%s", w1.Code, w1.Body.String())
	}
	if _, err := st.Get(resp.Slug); err == nil {
		t.Fatal("item still exists in store after DELETE")
	}

	w2 := httptest.NewRecorder()
	mux.ServeHTTP(w2, httptest.NewRequest(http.MethodGet, "/api/snippets/"+resp.Slug, nil))
	if w2.Code != http.StatusNotFound {
		t.Fatalf("get after delete: want 404, got %d", w2.Code)
	}

	w3 := httptest.NewRecorder()
	mux.ServeHTTP(w3, httptest.NewRequest(http.MethodDelete, "/api/snippets/"+resp.Slug, nil))
	if w3.Code != http.StatusNotFound {
		t.Fatalf("second delete: want 404, got %d", w3.Code)
	}

	// Non-burn file upload + DELETE removes file from disk
	wf := postMultipart(t, mux, "/api/files", nil, []multipartFile{
		{field: "file", name: "keep.bin", data: []byte("file-bytes")},
	})
	if wf.Code != http.StatusOK {
		t.Fatalf("upload: status=%d", wf.Code)
	}
	fResp := decodeSnippetResp(t, wf.Body.Bytes())
	fItem, err := st.Get(fResp.Slug)
	if err != nil {
		t.Fatalf("store.Get file: %v", err)
	}
	wd := httptest.NewRecorder()
	mux.ServeHTTP(wd, httptest.NewRequest(http.MethodDelete, "/api/snippets/"+fResp.Slug, nil))
	if wd.Code != http.StatusNoContent {
		t.Fatalf("delete file: want 204, got %d", wd.Code)
	}
	if _, err := os.Stat(fItem.FilePath); !os.IsNotExist(err) {
		t.Fatalf("uploaded file must be removed on DELETE (stat err=%v)", err)
	}
}

func TestRequestLogFiltersNoise(t *testing.T) {
	_, _, mux := newTestHandler(t)
	serveCapture := func() string {
		old := os.Stdout
		r, pw, err := os.Pipe()
		if err != nil {
			t.Fatalf("os.Pipe: %v", err)
		}
		os.Stdout = pw
		mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/healthz", nil))
		mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/sw.js", nil))
		mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/recent", nil))
		pw.Close()
		os.Stdout = old
		out, _ := io.ReadAll(r)
		r.Close()
		return string(out)
	}

	if !logx.SetLevel("info") {
		t.Fatal("SetLevel(info) must succeed")
	}
	defer logx.SetLevel("info")
	s := serveCapture()
	if strings.Contains(s, "GET /healthz") || strings.Contains(s, "GET /sw.js") {
		t.Fatalf("noise request must not be logged at info level: %q", s)
	}
	if strings.Contains(s, "GET /recent") {
		t.Fatalf("successful page view must not be logged at info level: %q", s)
	}

	if !logx.SetLevel("debug") {
		t.Fatal("SetLevel(debug) must succeed")
	}
	s = serveCapture()
	for _, want := range []string{"GET /healthz", "GET /sw.js", "GET /recent", "route=/recent", "status=200", "ip=192.0.2.1"} {
		if !strings.Contains(s, want) {
			t.Fatalf("debug log missing %q: %q", want, s)
		}
	}
}

func TestGetSnippetBurnLogs(t *testing.T) {
	_, _, mux := newTestHandler(t)
	w := postJSON(t, mux, `{"content":"rahasia","language":"plaintext","expires_in":3600,"burn":true}`)
	resp := decodeSnippetResp(t, w.Body.Bytes())

	old := os.Stdout
	r, pw, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = pw
	mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/snippets/"+resp.Slug, nil))
	pw.Close()
	os.Stdout = old
	out, _ := io.ReadAll(r)
	r.Close()

	if !strings.Contains(string(out), "burned on first serve") {
		t.Fatalf("Burn log missing in stdout: %q", string(out))
	}
	if !strings.Contains(string(out), resp.Slug) {
		t.Fatalf("Burn log missing slug %s: %q", resp.Slug, string(out))
	}
}

func TestShareGetRedirectsToHome(t *testing.T) {
	_, _, mux := newTestHandler(t)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/share", nil))
	if w.Code != http.StatusSeeOther {
		t.Fatalf("GET /share: want 303, got %d", w.Code)
	}
	if loc := w.Header().Get("Location"); loc != "/" {
		t.Fatalf("GET /share Location: want /, got %q", loc)
	}
	if cc := w.Header().Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("GET /share Cache-Control: want no-cache, got %q", cc)
	}
}

func TestSharePostSingleFile(t *testing.T) {
	for _, fieldName := range []string{"files", "file"} {
		t.Run("field_"+fieldName, func(t *testing.T) {
			_, _, mux := newTestHandler(t)
			payload := []byte("shared single file payload")
			w := postMultipart(t, mux, "/share", nil, []multipartFile{
				{field: fieldName, name: "note.txt", data: payload},
			})
			if w.Code != http.StatusSeeOther {
				t.Fatalf("POST /share single file: want 303, got %d body=%s", w.Code, w.Body.String())
			}
			loc := w.Header().Get("Location")
			if !strings.HasPrefix(loc, "/") || loc == "/" || loc == "/recent" {
				t.Fatalf("POST /share single file: expected /<slug> redirect, got %q", loc)
			}
			slug := strings.TrimPrefix(loc, "/")

			// Retrievable via /files/<slug>/note.txt
			wf := httptest.NewRecorder()
			mux.ServeHTTP(wf, httptest.NewRequest(http.MethodGet, "/files/"+slug+"/note.txt", nil))
			if wf.Code != http.StatusOK || !bytes.Equal(wf.Body.Bytes(), payload) {
				t.Fatalf("shared file fetch: status=%d body=%q", wf.Code, wf.Body.String())
			}
		})
	}
}

func TestSharePostMultipleFilesRedirectsToRecent(t *testing.T) {
	_, _, mux := newTestHandler(t)
	w := postMultipart(t, mux, "/share", nil, []multipartFile{
		{field: "files", name: "alpha.txt", data: []byte("first")},
		{field: "files", name: "beta.txt", data: []byte("second")},
	})
	if w.Code != http.StatusSeeOther {
		t.Fatalf("POST /share 2 files: want 303, got %d body=%s", w.Code, w.Body.String())
	}
	if loc := w.Header().Get("Location"); loc != "/recent" {
		t.Fatalf("POST /share 2 files Location: want /recent, got %q", loc)
	}

	wr := httptest.NewRecorder()
	mux.ServeHTTP(wr, httptest.NewRequest(http.MethodGet, "/api/recent", nil))
	if wr.Code != http.StatusOK {
		t.Fatalf("GET /api/recent: status=%d", wr.Code)
	}
	var items []store.Item
	if err := json.Unmarshal(wr.Body.Bytes(), &items); err != nil {
		t.Fatalf("decode /api/recent: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items in /api/recent, got %d", len(items))
	}
	seen := map[string]bool{}
	for _, it := range items {
		seen[it.Filename] = true
		wf := httptest.NewRecorder()
		mux.ServeHTTP(wf, httptest.NewRequest(http.MethodGet, "/files/"+it.Slug+"/"+it.Filename, nil))
		if wf.Code != http.StatusOK {
			t.Fatalf("shared multi file %s not retrievable: status=%d", it.Filename, wf.Code)
		}
	}
	if !seen["alpha.txt"] || !seen["beta.txt"] {
		t.Fatalf("missing uploaded files in /api/recent: %+v", seen)
	}
}

func TestSharePostTextAndURLDeduplication(t *testing.T) {
	cases := []struct {
		name   string
		fields map[string]string
		want   string
	}{
		{
			name: "distinct_title_text_url",
			fields: map[string]string{
				"title": "Judul",
				"text":  "Isi catatan",
				"url":   "https://example.com/a",
			},
			want: "Judul\nIsi catatan\nhttps://example.com/a",
		},
		{
			name: "url_already_inside_text",
			fields: map[string]string{
				"title": "Artikel",
				"text":  "Cek tautan https://example.com/b sekarang",
				"url":   "https://example.com/b",
			},
			want: "Artikel\nCek tautan https://example.com/b sekarang",
		},
		{
			name: "title_equals_text",
			fields: map[string]string{
				"title": "Sama persis",
				"text":  "Sama persis",
				"url":   "https://example.com/c",
			},
			want: "Sama persis\nhttps://example.com/c",
		},
		{
			name: "url_only_trimmed",
			fields: map[string]string{
				"title": "   ",
				"text":  "",
				"url":   "  https://example.com/d  ",
			},
			want: "https://example.com/d",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, mux := newTestHandler(t)
			w := postMultipart(t, mux, "/share", tc.fields, nil)
			if w.Code != http.StatusSeeOther {
				t.Fatalf("POST /share text: want 303, got %d body=%s", w.Code, w.Body.String())
			}
			loc := w.Header().Get("Location")
			if !strings.HasPrefix(loc, "/") || loc == "/" || loc == "/recent" {
				t.Fatalf("POST /share text: expected /<slug>, got %q", loc)
			}
			slug := strings.TrimPrefix(loc, "/")

			wg := httptest.NewRecorder()
			mux.ServeHTTP(wg, httptest.NewRequest(http.MethodGet, "/api/snippets/"+slug, nil))
			if wg.Code != http.StatusOK {
				t.Fatalf("GET /api/snippets/%s: status=%d", slug, wg.Code)
			}
			var got map[string]interface{}
			if err := json.Unmarshal(wg.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode snippet: %v", err)
			}
			if got["content"] != tc.want {
				t.Fatalf("shared content mismatch: want %q, got %q", tc.want, got["content"])
			}
			if got["language"] != "plaintext" {
				t.Fatalf("shared language mismatch: want plaintext, got %v", got["language"])
			}
		})
	}
}

func TestSharePostEmptyAndOversized(t *testing.T) {
	_, _, mux := newTestHandlerWithMaxUpload(t, 1024, 3600)

	// Empty payload -> 400
	wEmpty := postMultipart(t, mux, "/share", map[string]string{
		"title": "   ",
		"text":  "\n\t",
		"url":   "",
	}, nil)
	if wEmpty.Code != http.StatusBadRequest {
		t.Fatalf("empty share: want 400, got %d", wEmpty.Code)
	}
	if cc := wEmpty.Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("empty share error Cache-Control: want no-store, got %q", cc)
	}

	// Oversized payload -> 413
	wBig := postMultipart(t, mux, "/share", nil, []multipartFile{
		{field: "files", name: "huge.bin", data: bytes.Repeat([]byte("Z"), 2048)},
	})
	if wBig.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized share: want 413, got %d", wBig.Code)
	}
	if cc := wBig.Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("oversized share error Cache-Control: want no-store, got %q", cc)
	}
}

func TestCacheControlAndViteAssetsAndPWAHeaders(t *testing.T) {
	_, _, mux := newTestHandler(t)

	// GET / -> 200, Cache-Control: no-cache, no ?v=, no accept="*/*"
	wHome := httptest.NewRecorder()
	mux.ServeHTTP(wHome, httptest.NewRequest(http.MethodGet, "/", nil))
	if wHome.Code != http.StatusOK {
		t.Fatalf("GET /: want 200, got %d", wHome.Code)
	}
	if cc := wHome.Header().Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("GET / Cache-Control: want no-cache, got %q", cc)
	}
	homeBody := wHome.Body.String()
	if strings.Contains(homeBody, "?v=") {
		t.Fatal("GET / HTML must not contain ?v= query strings")
	}
	if strings.Contains(homeBody, `accept="*/*"`) {
		t.Fatal(`GET / HTML must not contain accept="*/*" on file input`)
	}

	// GET /recent -> 200, Cache-Control: no-store
	wRecent := httptest.NewRecorder()
	mux.ServeHTTP(wRecent, httptest.NewRequest(http.MethodGet, "/recent", nil))
	if wRecent.Code != http.StatusOK {
		t.Fatalf("GET /recent: want 200, got %d", wRecent.Code)
	}
	if cc := wRecent.Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("GET /recent Cache-Control: want no-store, got %q", cc)
	}

	// GET /{slug} -> 200, Cache-Control: no-store
	wc := postJSON(t, mux, `{"content":"cache check","language":"plaintext","expires_in":3600}`)
	created := decodeSnippetResp(t, wc.Body.Bytes())
	wView := httptest.NewRecorder()
	mux.ServeHTTP(wView, httptest.NewRequest(http.MethodGet, "/"+created.Slug, nil))
	if wView.Code != http.StatusOK {
		t.Fatalf("GET /%s: want 200, got %d", created.Slug, wView.Code)
	}
	if cc := wView.Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("GET /%s Cache-Control: want no-store, got %q", created.Slug, cc)
	}

	// GET /sw.js -> 200, Cache-Control: no-cache, Service-Worker-Allowed: /
	wSW := httptest.NewRecorder()
	mux.ServeHTTP(wSW, httptest.NewRequest(http.MethodGet, "/sw.js", nil))
	if wSW.Code != http.StatusOK {
		t.Fatalf("GET /sw.js: want 200, got %d", wSW.Code)
	}
	if cc := wSW.Header().Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("GET /sw.js Cache-Control: want no-cache, got %q", cc)
	}
	if swa := wSW.Header().Get("Service-Worker-Allowed"); swa != "/" {
		t.Fatalf("GET /sw.js Service-Worker-Allowed: want /, got %q", swa)
	}
	if strings.Contains(wSW.Body.String(), "?v=") || strings.Contains(wSW.Body.String(), "?fix1") {
		t.Fatal("sw.js must not contain ?v= or ?fix1 cache-bust query strings")
	}

	// GET /manifest.webmanifest -> 200, Cache-Control: no-cache, application/manifest+webmanifest, contains share_target
	wMan := httptest.NewRecorder()
	mux.ServeHTTP(wMan, httptest.NewRequest(http.MethodGet, "/manifest.webmanifest", nil))
	if wMan.Code != http.StatusOK {
		t.Fatalf("GET /manifest.webmanifest: want 200, got %d", wMan.Code)
	}
	if cc := wMan.Header().Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("GET /manifest.webmanifest Cache-Control: want no-cache, got %q", cc)
	}
	if ct := wMan.Header().Get("Content-Type"); !strings.Contains(ct, "application/manifest+webmanifest") {
		t.Fatalf("GET /manifest.webmanifest Content-Type: want application/manifest+webmanifest, got %q", ct)
	}
	if !strings.Contains(wMan.Body.String(), `"share_target"`) {
		t.Fatal("manifest.webmanifest must contain share_target")
	}

	// GET /assets/nonexistent.js -> 404 WITHOUT immutable
	w404 := httptest.NewRecorder()
	mux.ServeHTTP(w404, httptest.NewRequest(http.MethodGet, "/assets/nonexistent.js", nil))
	if w404.Code != http.StatusNotFound {
		t.Fatalf("GET /assets/nonexistent.js: want 404, got %d", w404.Code)
	}
	if cc := w404.Header().Get("Cache-Control"); strings.Contains(cc, "immutable") {
		t.Fatalf("404 asset response must NOT have immutable Cache-Control, got %q", cc)
	}

	// GET /assets/<manifest-js-and-css> -> 200 with Cache-Control: public, max-age=31536000, immutable
	manifestBytes, err := fs.ReadFile(public.FS, ".vite/manifest.json")
	if err == nil {
		var mf map[string]struct {
			File string `json:"file"`
		}
		if err := json.Unmarshal(manifestBytes, &mf); err != nil {
			t.Fatalf("parse .vite/manifest.json: %v", err)
		}
		checkedAssets := 0
		for entry, info := range mf {
			if info.File == "" {
				continue
			}
			assetURL := "/" + strings.TrimPrefix(info.File, "/")
			wAsset := httptest.NewRecorder()
			mux.ServeHTTP(wAsset, httptest.NewRequest(http.MethodGet, assetURL, nil))
			if wAsset.Code != http.StatusOK {
				t.Fatalf("GET %s (entry %s): want 200, got %d", assetURL, entry, wAsset.Code)
			}
			wantCC := "public, max-age=31536000, immutable"
			if cc := wAsset.Header().Get("Cache-Control"); cc != wantCC {
				t.Fatalf("GET %s Cache-Control: want %q, got %q", assetURL, wantCC, cc)
			}
			if wAsset.Body.Len() == 0 {
				t.Fatalf("GET %s returned empty body", assetURL)
			}
			checkedAssets++
		}
		if checkedAssets == 0 {
			t.Fatal(".vite/manifest.json had no asset files to verify")
		}
	}
}

func TestConfigExpiryPreservedForNonBurn(t *testing.T) {
	_, st, mux := newTestHandler(t)
	w := postJSON(t, mux, `{"content":"timed","language":"plaintext","expires_in":7200,"burn":false}`)
	if w.Code != http.StatusOK {
		t.Fatalf("create: status=%d", w.Code)
	}
	resp := decodeSnippetResp(t, w.Body.Bytes())
	if resp.ExpiresAt == nil {
		t.Fatal("non-burn timed snippet must return non-nil expires_at")
	}
	delta := time.Until(*resp.ExpiresAt)
	if delta < 7190*time.Second || delta > 7210*time.Second {
		t.Fatalf("non-burn expires_in=7200 delta mismatch: %v", delta)
	}
	item, err := st.Get(resp.Slug)
	if err != nil {
		t.Fatalf("store.Get: %v", err)
	}
	if item.Permanent {
		t.Fatal("non-burn timed snippet must have Permanent=false")
	}
}
