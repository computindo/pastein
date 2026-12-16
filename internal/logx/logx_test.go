package logx

import (
	"io"
	"os"
	"strings"
	"testing"
)

// captureStdout menjalankan fn dengan os.Stdout dialihkan ke pipe
// dan mengembalikan teks yang tertangkap.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, pw, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = pw
	fn()
	pw.Close()
	os.Stdout = old
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read pipe: %v", err)
	}
	return string(out)
}

func TestLevelFiltersDebugByDefault(t *testing.T) {
	if !SetLevel("info") {
		t.Fatal("SetLevel(info) harus sukses")
	}
	defer SetLevel("info")

	out := captureStdout(t, func() {
		Debug("ctx", "hidden debug message")
		Info("ctx", "visible info message")
	})
	if strings.Contains(out, "hidden debug message") {
		t.Fatalf("pesan DEBUG tidak boleh tampil pada level info: %q", out)
	}
	if !strings.Contains(out, "visible info message") {
		t.Fatalf("pesan INFO harus tampil pada level info: %q", out)
	}
}

func TestFieldsFormatAndDebugLevel(t *testing.T) {
	if !SetLevel("debug") {
		t.Fatal("SetLevel(debug) harus sukses")
	}
	defer SetLevel("info")

	out := captureStdout(t, func() {
		DebugF("Request", "GET /x", "status=200", "ip=127.0.0.1")
		InfoF("Create", "text submitted", "slug=abc12345", "words=42", "burn=true", "ttl=1h")
	})
	for _, want := range []string{
		"[DEBUG]",
		"GET /x {status=200, ip=127.0.0.1}",
		"[INFO]",
		"text submitted {slug=abc12345, words=42, burn=true, ttl=1h}",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("output log kurang %q: %q", want, out)
		}
	}
}

func TestSetLevelInvalidKeepsCurrent(t *testing.T) {
	if !SetLevel("warn") {
		t.Fatal("SetLevel(warn) harus sukses")
	}
	defer SetLevel("info")

	if SetLevel("bogus-level") {
		t.Fatal("SetLevel(bogus-level) harus gagal")
	}
	if CurrentLevel() != LevelWarn {
		t.Fatalf("level berubah setelah input invalid: got %s want warn", CurrentLevel().LevelName())
	}
	if lv, ok := ParseLevel("DEBUG"); !ok || lv != LevelDebug {
		t.Fatalf("ParseLevel case-insensitive gagal: %v %v", lv, ok)
	}
}
