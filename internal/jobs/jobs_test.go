package jobs

import "testing"

func TestStoreCreatesQueuedJob(t *testing.T) {
	store := NewStore()

	job := store.Create("https://example.com/video", "mp4", "best")

	if job.ID == "" {
		t.Fatal("job ID is empty")
	}
	if job.Status != StatusQueued {
		t.Fatalf("Status = %s, want %s", job.Status, StatusQueued)
	}
	if job.SourceURL != "https://example.com/video" {
		t.Fatalf("SourceURL = %q", job.SourceURL)
	}
}

func TestStoreTransitionsJobToSucceeded(t *testing.T) {
	store := NewStore()
	job := store.Create("https://example.com/video", "mp4", "best")

	if err := store.MarkRunning(job.ID); err != nil {
		t.Fatalf("MarkRunning() error = %v", err)
	}
	if err := store.MarkSucceeded(job.ID, "video.mp4", "video/mp4", 123); err != nil {
		t.Fatalf("MarkSucceeded() error = %v", err)
	}

	got, ok := store.Get(job.ID)
	if !ok {
		t.Fatal("job not found")
	}
	if got.Status != StatusSucceeded {
		t.Fatalf("Status = %s, want %s", got.Status, StatusSucceeded)
	}
	if got.OutputPath != "video.mp4" || got.SizeBytes != 123 {
		t.Fatalf("unexpected output fields: %+v", got)
	}
}

func TestStoreRejectsInvalidTransition(t *testing.T) {
	store := NewStore()
	job := store.Create("https://example.com/video", "mp4", "best")

	if err := store.MarkSucceeded(job.ID, "video.mp4", "video/mp4", 123); err == nil {
		t.Fatal("MarkSucceeded() error = nil, want error")
	}
}

func TestStoreReturnsCopies(t *testing.T) {
	store := NewStore()
	job := store.Create("https://example.com/video", "mp4", "best")

	got, ok := store.Get(job.ID)
	if !ok {
		t.Fatal("job not found")
	}
	got.Status = StatusFailed

	again, _ := store.Get(job.ID)
	if again.Status != StatusQueued {
		t.Fatalf("stored status = %s, want %s", again.Status, StatusQueued)
	}
}
