// Package store menyimpan semua item pastein (snippet text dan file
// upload) sebagai JSON per-slug di DATA_DIR, plus metadata upload di
// folder uploads/. Tidak ada database eksternal: satu file JSON = satu item.
package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Item adalah unit data pastein — snippet text atau file upload.
// Kolom Burn/Burned mengimplementasikan burn-after-read: marker Burned
// ditulis handler SEBELUM isi di-serve (first delivery wins), metadata
// tetap di-keep sampai TTL habis agar baca kedua dapat pesan spesifik.
type Item struct {
	Slug      string `json:"slug"`
	Type      string `json:"type"` // "text" atau "file"
	Content   string `json:"content"`
	Language  string `json:"language"`
	Filename  string `json:"filename"`
	FilePath  string `json:"file_path"`
	FileSize  int64  `json:"file_size"`
	MimeType  string `json:"mime_type"`
	Permanent bool   `json:"permanent"` // true = tanpa expiry
	Burn      bool   `json:"burn"`
	Burned    bool   `json:"burned"`
	CreatedAt string `json:"created_at"` // RFC3339
	ExpiresAt string `json:"expires_at"` // RFC3339, kosong bila permanent
}

// Storage menyediakan akses file-based store di sebuah dataDir.
type Storage struct {
	dataDir    string
	itemsDir   string
	uploadsDir string
}

// New membuka store di dataDir dan memastikan folder items/ & uploads/ ada.
func New(dataDir string) *Storage {
	s := &Storage{
		dataDir:    dataDir,
		itemsDir:   filepath.Join(dataDir, "items"),
		uploadsDir: filepath.Join(dataDir, "uploads"),
	}
	os.MkdirAll(s.itemsDir, 0755)
	os.MkdirAll(s.uploadsDir, 0755)
	return s
}

// Save menulis metadata item ke file JSON per-slug.
func (s *Storage) Save(item *Item) error {
	path := filepath.Join(s.itemsDir, item.Slug+".json")
	data, err := json.Marshal(item)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Get membaca metadata item per-slug; error bila slug tidak ada.
func (s *Storage) Get(slug string) (*Item, error) {
	path := filepath.Join(s.itemsDir, slug+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var item Item
	if err := json.Unmarshal(data, &item); err != nil {
		return nil, err
	}
	return &item, nil
}

// Exists memeriksa apakah slug sudah terpakai.
func (s *Storage) Exists(slug string) bool {
	path := filepath.Join(s.itemsDir, slug+".json")
	_, err := os.Stat(path)
	return err == nil
}

// Delete menghapus metadata slug beserta file upload-nya (bila ada).
func (s *Storage) Delete(slug string) error {
	item, err := s.Get(slug)
	if err != nil {
		return err
	}
	if item.FilePath != "" {
		os.Remove(item.FilePath)
	}
	path := filepath.Join(s.itemsDir, slug+".json")
	return os.Remove(path)
}

// ListExpired mengembalikan semua item yang TTL-nya sudah lewat
// (permanent tidak pernah masuk daftar).
func (s *Storage) ListExpired() ([]*Item, error) {
	files, err := os.ReadDir(s.itemsDir)
	if err != nil {
		return nil, err
	}
	var items []*Item
	now := time.Now()
	for _, f := range files {
		if filepath.Ext(f.Name()) != ".json" {
			continue
		}
		slug := f.Name()[:len(f.Name())-5]
		item, err := s.Get(slug)
		if err != nil {
			continue
		}
		if !item.Permanent && item.ExpiresAt != "" {
			expires, err := time.Parse(time.RFC3339, item.ExpiresAt)
			if err == nil && now.After(expires) {
				items = append(items, item)
			}
		}
	}
	return items, nil
}

// UploadsDir mengembalikan folder tempat file upload disimpan.
func (s *Storage) UploadsDir() string {
	return s.uploadsDir
}

// DataDir mengembalikan direktori data store.
func (s *Storage) DataDir() string {
	return s.dataDir
}

// ListRecent mengembalikan semua item yang belum expired, terbaru dulu.
// Item yang sudah burned di-skip (tidak tampil di recent).
func (s *Storage) ListRecent() ([]*Item, error) {
	entries, err := os.ReadDir(s.itemsDir)
	if err != nil {
		return nil, err
	}
	items := []*Item{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		item, err := s.Get(e.Name()[:len(e.Name())-5])
		if err != nil {
			continue
		}
		if !item.Permanent && item.ExpiresAt != "" {
			if expires, err := time.Parse(time.RFC3339, item.ExpiresAt); err == nil && time.Now().After(expires) {
				continue
			}
		}
		if item.Burn && item.Burned {
			continue // sudah diburn — tidak tampil di recent
		}
		items = append(items, item)
	}
	// RFC3339 UTC dari server: urutan leksikografis = urutan waktu
	sort.Slice(items, func(i, j int) bool {
		return items[i].CreatedAt > items[j].CreatedAt
	})
	return items, nil
}
