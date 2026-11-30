// Command cammap-share keeps CamMap share links. A CamMap tab posts
// one map as JSON and gets back a long random token; anyone opening
// the share link with that token gets the exact map bytes back. There
// are no accounts, no logins, and no photo hosting: shares are
// immutable JSON files, one per share, in a single directory.
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := LoadConfig()
	store, err := NewStore(cfg.ShareDir)
	if err != nil {
		diag.Error("startup failed", "reason", err.Error())
		os.Exit(1)
	}
	diag.Info("starting",
		"port", cfg.Port,
		"share_dir", cfg.ShareDir,
		"shares_open", cfg.SharesOpen,
		"shares", store.Count(),
	)

	server := NewServer(cfg, store)
	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
	}()

	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		diag.Error("server failed", "reason", err.Error())
		os.Exit(1)
	}
	diag.Info("stopped")
}
