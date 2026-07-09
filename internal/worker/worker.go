package worker

import (
	"context"
	"errors"
	"time"

	"downloader-codex-2607/internal/downloader"
	"downloader-codex-2607/internal/jobs"
)

type Config struct {
	Workers    int
	JobTimeout time.Duration
}

type Downloader interface {
	Download(ctx context.Context, req downloader.Request) (downloader.Result, error)
}

type Pool struct {
	cfg        Config
	store      *jobs.Store
	downloader Downloader
	queue      chan string
}

func New(cfg Config, store *jobs.Store, dl Downloader) *Pool {
	if cfg.Workers <= 0 {
		cfg.Workers = 1
	}
	if cfg.JobTimeout <= 0 {
		cfg.JobTimeout = 30 * time.Minute
	}
	return &Pool{
		cfg:        cfg,
		store:      store,
		downloader: dl,
		queue:      make(chan string, cfg.Workers*16),
	}
}

func (p *Pool) Start(ctx context.Context) {
	for i := 0; i < p.cfg.Workers; i++ {
		go p.worker(ctx)
	}
}

func (p *Pool) Submit(jobID string) error {
	select {
	case p.queue <- jobID:
		return nil
	default:
		return errors.New("worker queue is full")
	}
}

func (p *Pool) worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case jobID := <-p.queue:
			p.runJob(ctx, jobID)
		}
	}
}

func (p *Pool) runJob(parent context.Context, jobID string) {
	job, ok := p.store.Get(jobID)
	if !ok {
		return
	}

	if err := p.store.MarkRunning(jobID); err != nil {
		return
	}

	ctx, cancel := context.WithTimeout(parent, p.cfg.JobTimeout)
	defer cancel()

	result, err := p.downloader.Download(ctx, downloader.Request{
		JobID:  job.ID,
		URL:    job.SourceURL,
		Format: job.RequestedFormat,
	})
	if err != nil {
		_ = p.store.MarkFailed(jobID, downloader.Code(err), err.Error())
		return
	}

	_ = p.store.MarkSucceeded(jobID, result.Path, result.ContentType, result.SizeBytes)
}
