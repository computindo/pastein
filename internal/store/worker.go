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
		logx.ErrorF("cleanup", "error listing expired items: "+err.Error())
		return
	}

	for _, item := range items {
		if err := store.Delete(item.Slug); err != nil {
			logx.ErrorF("cleanup", "error deleting "+item.Slug+": "+err.Error(),
				fmt.Sprintf("slug=%s", item.Slug))
		} else {
			logx.InfoF("cleanup", "deleted expired item "+item.Slug,
				fmt.Sprintf("slug=%s", item.Slug))
		}
	}

	if len(items) > 0 {
		logx.InfoF("cleanup", fmt.Sprintf("removed %d expired items", len(items)),
			fmt.Sprintf("count=%d", len(items)))
	}
}
