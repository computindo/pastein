package store

import (
	"fmt"
	"time"

	"pastein/internal/logx"
)

// StartWorker menjalankan loop cleanup periodik: tiap interval, semua
// item yang TTL-nya lewat dihapus total (metadata + file upload).
// Jalankan dalam goroutine terpisah dari main.
func StartWorker(store *Storage, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		cleanup(store)
	}
}

// cleanup menghapus semua item expired satu per satu.
func cleanup(store *Storage) {
	items, err := store.ListExpired()
	if err != nil {
		logx.Error("cleanup", "error listing expired items: "+err.Error())
		return
	}

	for _, item := range items {
		if err := store.Delete(item.Slug); err != nil {
			logx.Error("cleanup", "error deleting "+item.Slug+": "+err.Error())
		} else {
			logx.Info("cleanup", "deleted expired item "+item.Slug)
		}
	}

	if len(items) > 0 {
		logx.Info("cleanup", fmt.Sprintf("removed %d expired items", len(items)))
	}
}
