package worker

import (
	"context"
	"errors"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"downloader-codex-2607/internal/downloader"
	"downloader-codex-2607/internal/jobs"
)

type fakeDownloader struct {
	active    atomic.Int32
	maxActive atomic.Int32
	err       error
}

func (d *fakeDownloader) Download(ctx context.Context, req downloader.Request) (downloader.Result, error) {
	current := d.active.Add(1)
	for {
		max := d.maxActive.Load()
		if current <= max || d.maxActive.CompareAndSwap(max, current) {
			break
		}
	}
	defer d.active.Add(-1)

	select {
	case <-time.After(20 * time.Millisecond):
	case <-ctx.Done():
		return downloader.Result{}, ctx.Err()
	}
	if d.err != nil {
		return downloader.Result{}, d.err
	}
	return downloader.Result{
		Path:        filepath.Join("data", req.JobID, "output.mp4"),
		ContentType: "video/mp4",
		SizeBytes:   10,
	}, nil
}

func TestPoolRunsSubmittedJobs(t *testing.T) {
	store := jobs.NewStore()
	job := store.Create("https://example.com/video", "mp4", "best")
	pool := New(Config{Workers: 1, JobTimeout: time.Second}, store, &fakeDownloader{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pool.Start(ctx)

	if err := pool.Submit(job.ID); err != nil {
		t.Fatalf("Submit() error = %v", err)
	}

	waitForStatus(t, store, job.ID, jobs.StatusSucceeded)
}

func TestPoolMarksFailedDownload(t *testing.T) {
	store := jobs.NewStore()
	job := store.Create("https://example.com/video", "mp4", "best")
	pool := New(Config{Workers: 1, JobTimeout: time.Second}, store, &fakeDownloader{err: errors.New("boom")})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pool.Start(ctx)

	if err := pool.Submit(job.ID); err != nil {
		t.Fatalf("Submit() error = %v", err)
	}

	waitForStatus(t, store, job.ID, jobs.StatusFailed)
}

func TestPoolBoundsConcurrency(t *testing.T) {
	store := jobs.NewStore()
	dl := &fakeDownloader{}
	pool := New(Config{Workers: 2, JobTimeout: time.Second}, store, dl)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pool.Start(ctx)

	for i := 0; i < 5; i++ {
		job := store.Create("https://example.com/video", "mp4", "best")
		if err := pool.Submit(job.ID); err != nil {
			t.Fatalf("Submit() error = %v", err)
		}
	}

	time.Sleep(40 * time.Millisecond)
	if got := dl.maxActive.Load(); got > 2 {
		t.Fatalf("max active downloads = %d, want <= 2", got)
	}
}

func waitForStatus(t *testing.T, store *jobs.Store, id string, want jobs.Status) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		job, _ := store.Get(id)
		if job.Status == want {
			return
		}
		time.Sleep(time.Millisecond)
	}
	job, _ := store.Get(id)
	t.Fatalf("status = %s, want %s", job.Status, want)
}
