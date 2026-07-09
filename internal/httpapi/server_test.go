package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"downloader-codex-2607/internal/jobs"
)

type fakeSubmitter struct {
	submitted string
	err       error
}

func (s *fakeSubmitter) Submit(id string) error {
	s.submitted = id
	return s.err
}

func TestHealthz(t *testing.T) {
	server := New(jobs.NewStore(), &fakeSubmitter{})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestCreateJobValidatesAndSubmits(t *testing.T) {
	store := jobs.NewStore()
	submitter := &fakeSubmitter{}
	server := New(store, submitter)

	body := strings.NewReader(`{"url":"https://example.com/video","format":"mp4","quality":"best"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/jobs", body)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202; body=%s", rec.Code, rec.Body.String())
	}

	var response map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response["jobId"] == "" || response["status"] != string(jobs.StatusQueued) {
		t.Fatalf("unexpected response: %#v", response)
	}
	if submitter.submitted == "" {
		t.Fatal("job was not submitted")
	}
}

func TestCreateJobRejectsUnsafeURL(t *testing.T) {
	server := New(jobs.NewStore(), &fakeSubmitter{})

	body := strings.NewReader(`{"url":"http://127.0.0.1/video"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/jobs", body)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestGetJob(t *testing.T) {
	store := jobs.NewStore()
	job := store.Create("https://example.com/video", "mp4", "best")
	server := New(store, &fakeSubmitter{})

	req := httptest.NewRequest(http.MethodGet, "/api/jobs/"+job.ID, nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestDownloadCompletedFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "output.mp4")
	if err := os.WriteFile(path, []byte("video"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	store := jobs.NewStore()
	job := store.Create("https://example.com/video", "mp4", "best")
	if err := store.MarkRunning(job.ID); err != nil {
		t.Fatalf("MarkRunning() error = %v", err)
	}
	if err := store.MarkSucceeded(job.ID, path, "video/mp4", 5); err != nil {
		t.Fatalf("MarkSucceeded() error = %v", err)
	}
	server := New(store, &fakeSubmitter{})

	req := httptest.NewRequest(http.MethodGet, "/api/jobs/"+job.ID+"/file", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if rec.Body.String() != "video" {
		t.Fatalf("body = %q, want video", rec.Body.String())
	}
}
