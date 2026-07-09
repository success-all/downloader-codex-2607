package downloader

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

type fakeRunner struct {
	name      string
	args      []string
	outputDir string
	err       error
}

func (r *fakeRunner) Run(_ context.Context, name string, args ...string) error {
	r.name = name
	r.args = append([]string(nil), args...)
	if r.outputDir != "" {
		if err := os.WriteFile(filepath.Join(r.outputDir, "output.mp4"), []byte("video"), 0o644); err != nil {
			return err
		}
	}
	return r.err
}

func TestDownloadRunsYTDLPWithSafeArguments(t *testing.T) {
	dir := t.TempDir()
	runner := &fakeRunner{outputDir: filepath.Join(dir, "jobs", "job1")}
	d := New(Config{DataDir: dir, MaxFileSizeBytes: 1024 * 1024}, runner)

	result, err := d.Download(context.Background(), Request{
		JobID:  "job1",
		URL:    "https://example.com/video",
		Format: "mp4",
	})
	if err != nil {
		t.Fatalf("Download() error = %v", err)
	}

	if runner.name != "yt-dlp" {
		t.Fatalf("runner name = %q, want yt-dlp", runner.name)
	}
	if len(runner.args) == 0 {
		t.Fatal("runner args are empty")
	}
	if runner.args[len(runner.args)-1] != "https://example.com/video" {
		t.Fatalf("last arg = %q, want source URL", runner.args[len(runner.args)-1])
	}
	if result.Path == "" || filepath.Dir(result.Path) != filepath.Join(dir, "jobs", "job1") {
		t.Fatalf("unexpected result path: %q", result.Path)
	}
}

func TestDownloadRejectsOversizedOutput(t *testing.T) {
	dir := t.TempDir()
	runner := runnerFunc(func(_ context.Context, _ string, _ ...string) error {
		return os.WriteFile(filepath.Join(dir, "jobs", "job1", "output.mp4"), []byte("too large"), 0o644)
	})
	d := New(Config{DataDir: dir, MaxFileSizeBytes: 3}, runner)

	_, err := d.Download(context.Background(), Request{
		JobID: "job1",
		URL:   "https://example.com/video",
	})
	if err == nil {
		t.Fatal("Download() error = nil, want error")
	}
	if Code(err) != "too_large" {
		t.Fatalf("Code(err) = %q, want too_large", Code(err))
	}
}

type runnerFunc func(context.Context, string, ...string) error

func (fn runnerFunc) Run(ctx context.Context, name string, args ...string) error {
	return fn(ctx, name, args...)
}
