package storage

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Kontrak v0.1.0 — dibeakukan SEBELUM restructure (ticket 02).
// Jangan ubah semantik ini saat refactor; assertion di-update hanya jika
// spesifikasi berubah secara eksplisit (lihat build skill §Failure Handling).

func newTestStore(t *testing.T) *Storage {
	t.Helper()
	return New(t.TempDir())
}

func TestSaveGetRoundtrip(t *testing.T) {
	s := newTestStore(t)
	item := &Item{
		Slug:      "abc12345",
		Type:      "text",
		Content:   "hello pastein",
		Language:  "plaintext",
		Burn:      true,
		CreatedAt: "2026-12-11T00:00:00Z",
		ExpiresAt: "2026-12-11T01:00:00Z",
	}
	if err := s.Save(item); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := s.Get("abc12345")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Slug != item.Slug || got.Type != item.Type || got.Content != item.Content ||
		got.Language != item.Language || got.Burn != item.Burn ||
		got.CreatedAt != item.CreatedAt || got.ExpiresAt != item.ExpiresAt {
		t.Fatalf("roundtrip mismatch: got %+v want %+v", got, item)
	}
}

func TestGetUnknownSlugNotFound(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.Get("nonexist"); err == nil {
		t.Fatal("want error for unknown slug, got nil")
	}
}

func TestListRecentSkipsBurned(t *testing.T) {
	s := newTestStore(t)
	future := time.Now().Add(time.Hour).Format(time.RFC3339)
	if err := s.Save(&Item{Slug: "live1", Type: "text", Content: "a", ExpiresAt: future, CreatedAt: "2026-12-11T01:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(&Item{Slug: "burned1", Type: "text", Burn: true, Burned: true, ExpiresAt: future, CreatedAt: "2026-12-11T02:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	items, err := s.ListRecent()
	if err != nil {
		t.Fatalf("ListRecent: %v", err)
	}
	if len(items) != 1 || items[0].Slug != "live1" {
		t.Fatalf("want only live1, got %+v", items)
	}
}

func TestListRecentSkipsExpired(t *testing.T) {
	s := newTestStore(t)
	past := time.Now().Add(-time.Hour).Format(time.RFC3339)
	future := time.Now().Add(time.Hour).Format(time.RFC3339)
	s.Save(&Item{Slug: "old1", Type: "text", ExpiresAt: past, CreatedAt: "2026-12-11T00:00:00Z"})
	s.Save(&Item{Slug: "new1", Type: "text", ExpiresAt: future, CreatedAt: "2026-12-11T01:00:00Z"})
	items, err := s.ListRecent()
	if err != nil {
		t.Fatalf("ListRecent: %v", err)
	}
	if len(items) != 1 || items[0].Slug != "new1" {
		t.Fatalf("want only new1, got %+v", items)
	}
}

func TestListRecentNewestFirst(t *testing.T) {
	s := newTestStore(t)
	future := time.Now().Add(time.Hour).Format(time.RFC3339)
	s.Save(&Item{Slug: "older", Type: "text", ExpiresAt: future, CreatedAt: "2026-12-11T00:00:00Z"})
	s.Save(&Item{Slug: "newer", Type: "text", ExpiresAt: future, CreatedAt: "2026-12-11T05:00:00Z"})
	items, _ := s.ListRecent()
	if len(items) != 2 || items[0].Slug != "newer" || items[1].Slug != "older" {
		t.Fatalf("want newest first, got %+v", items)
	}
}

func TestListExpiredOnlyExpired(t *testing.T) {
	s := newTestStore(t)
	past := time.Now().Add(-time.Hour).Format(time.RFC3339)
	future := time.Now().Add(time.Hour).Format(time.RFC3339)
	s.Save(&Item{Slug: "expired1", Type: "text", ExpiresAt: past})
	s.Save(&Item{Slug: "live1", Type: "text", ExpiresAt: future})
	s.Save(&Item{Slug: "perm1", Type: "text", Permanent: true})
	items, err := s.ListExpired()
	if err != nil {
		t.Fatalf("ListExpired: %v", err)
	}
	if len(items) != 1 || items[0].Slug != "expired1" {
		t.Fatalf("want only expired1, got %+v", items)
	}
}

func TestDeleteRemovesFileAndMetadata(t *testing.T) {
	s := newTestStore(t)
	os.MkdirAll(s.UploadsDir(), 0755)
	uploadPath := filepath.Join(s.UploadsDir(), "xyz78999_report.txt")
	if err := os.WriteFile(uploadPath, []byte("payload"), 0644); err != nil {
		t.Fatal(err)
	}
	s.Save(&Item{Slug: "xyz78999", Type: "file", Filename: "report.txt", FilePath: uploadPath})
	if err := s.Delete("xyz78999"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := s.Get("xyz78999"); err == nil {
		t.Fatal("metadata masih ada setelah delete")
	}
	if _, err := os.Stat(uploadPath); !os.IsNotExist(err) {
		t.Fatal("file upload masih ada setelah delete")
	}
}

func TestBurnedMetadataKeptUntilTTL(t *testing.T) {
	// Kontrak: marker Burned ditulis, metadata tetap di-keep sampai TTL habis
	// (cleanup ListExpired yang purge) — bukan delete-after-serve.
	s := newTestStore(t)
	future := time.Now().Add(time.Hour).Format(time.RFC3339)
	s.Save(&Item{Slug: "burnkeep", Type: "text", Burn: true, Burned: true, ExpiresAt: future})
	if _, err := s.Get("burnkeep"); err != nil {
		t.Fatalf("metadata burned harus di-keep: %v", err)
	}
	items, _ := s.ListExpired()
	if len(items) != 0 {
		t.Fatalf("burned belum expired tidak boleh ter-purge, got %+v", items)
	}
}
