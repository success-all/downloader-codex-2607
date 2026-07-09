package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"downloader-codex-2607/internal/config"
	"downloader-codex-2607/internal/downloader"
	"downloader-codex-2607/internal/httpapi"
	"downloader-codex-2607/internal/jobs"
	"downloader-codex-2607/internal/worker"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		log.Fatalf("create data dir: %v", err)
	}

	store := jobs.NewStore()
	dl := downloader.New(downloader.Config{
		DataDir:          cfg.DataDir,
		MaxFileSizeBytes: cfg.MaxFileSizeBytes,
	}, nil)
	pool := worker.New(worker.Config{
		Workers:    cfg.MaxConcurrentJobs,
		JobTimeout: cfg.JobTimeout,
	}, store, dl)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pool.Start(ctx)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpapi.New(store, pool),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	log.Printf("listening on :%s", cfg.Port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("http server: %v", err)
	}
}
