package jobs

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"
)

type Status string

const (
	StatusQueued    Status = "queued"
	StatusRunning   Status = "running"
	StatusSucceeded Status = "succeeded"
	StatusFailed    Status = "failed"
	StatusCancelled Status = "cancelled"
)

type Job struct {
	ID              string    `json:"jobId"`
	SourceURL       string    `json:"sourceUrl"`
	RequestedFormat string    `json:"requestedFormat"`
	Quality         string    `json:"quality"`
	Status          Status    `json:"status"`
	ProgressPercent int       `json:"progressPercent"`
	OutputPath      string    `json:"-"`
	Filename        string    `json:"filename,omitempty"`
	ContentType     string    `json:"contentType,omitempty"`
	SizeBytes       int64     `json:"sizeBytes,omitempty"`
	ErrorCode       string    `json:"errorCode,omitempty"`
	ErrorMessage    string    `json:"message,omitempty"`
	CreatedAt       time.Time `json:"createdAt"`
	StartedAt       time.Time `json:"startedAt,omitempty"`
	FinishedAt      time.Time `json:"finishedAt,omitempty"`
}

type Store struct {
	mu   sync.RWMutex
	jobs map[string]Job
}

func NewStore() *Store {
	return &Store{jobs: make(map[string]Job)}
}

func (s *Store) Create(sourceURL, requestedFormat, quality string) Job {
	job := Job{
		ID:              newID(),
		SourceURL:       sourceURL,
		RequestedFormat: requestedFormat,
		Quality:         quality,
		Status:          StatusQueued,
		CreatedAt:       time.Now().UTC(),
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.jobs[job.ID] = job
	return job
}

func (s *Store) Get(id string) (Job, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	job, ok := s.jobs[id]
	return job, ok
}

func (s *Store) MarkRunning(id string) error {
	return s.update(id, func(job *Job) error {
		if job.Status != StatusQueued {
			return invalidTransition(job.Status, StatusRunning)
		}
		job.Status = StatusRunning
		job.StartedAt = time.Now().UTC()
		job.ProgressPercent = 1
		return nil
	})
}

func (s *Store) MarkSucceeded(id, outputPath, contentType string, sizeBytes int64) error {
	return s.update(id, func(job *Job) error {
		if job.Status != StatusRunning {
			return invalidTransition(job.Status, StatusSucceeded)
		}
		job.Status = StatusSucceeded
		job.ProgressPercent = 100
		job.OutputPath = outputPath
		job.Filename = filenameFromPath(outputPath)
		job.ContentType = contentType
		job.SizeBytes = sizeBytes
		job.FinishedAt = time.Now().UTC()
		return nil
	})
}

func (s *Store) MarkFailed(id, code, message string) error {
	return s.update(id, func(job *Job) error {
		if job.Status != StatusQueued && job.Status != StatusRunning {
			return invalidTransition(job.Status, StatusFailed)
		}
		job.Status = StatusFailed
		job.ErrorCode = code
		job.ErrorMessage = message
		job.FinishedAt = time.Now().UTC()
		return nil
	})
}

func (s *Store) update(id string, mutate func(*Job) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	job, ok := s.jobs[id]
	if !ok {
		return errors.New("job not found")
	}
	if err := mutate(&job); err != nil {
		return err
	}
	s.jobs[id] = job
	return nil
}

func invalidTransition(from, to Status) error {
	return fmt.Errorf("invalid job transition from %s to %s", from, to)
}

func newID() string {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(bytes[:])
}

func filenameFromPath(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' || path[i] == '\\' {
			return path[i+1:]
		}
	}
	return path
}
