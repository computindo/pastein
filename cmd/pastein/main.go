// Command pastein is the HTTP server entrypoint: it loads runtime configuration,
// initializes the file-backed store and expiration worker, and serves requests
// via internal/web.
package main

import (
	"fmt"
	"net/http"
	"time"

	"pastein/internal/config"
	"pastein/internal/logx"
	"pastein/internal/store"
	"pastein/internal/web"
)

func main() {
	cfg := config.Load()

	st := store.New(cfg.DataDir)
	go store.StartWorker(st, time.Duration(cfg.CleanupInterval)*time.Second)

	h := web.New(st, cfg.BaseURL, cfg.MaxUploadSize, cfg.DefaultExpiry)
	addr := ":" + cfg.Port
	logx.InfoF("Server", "PASTEIN starting on "+addr,
		fmt.Sprintf("log_level=%s", logx.CurrentLevel().LevelName()))
	if err := http.ListenAndServe(addr, h.Router()); err != nil {
		logx.Error("Server", "Fatal: "+err.Error())
	}
}
