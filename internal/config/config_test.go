package config

import (
	"testing"
	"time"
)

func TestLoadUsesDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("DATA_DIR", "")
	t.Setenv("MAX_CONCURRENT_JOBS", "")
	t.Setenv("MAX_FILE_SIZE_MB", "")
	t.Setenv("JOB_TIMEOUT_SECONDS", "")
	t.Setenv("JOB_RETENTION_HOURS", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Port != "8080" {
		t.Fatalf("Port = %q, want 8080", cfg.Port)
	}
	if cfg.DataDir != "/data" {
		t.Fatalf("DataDir = %q, want /data", cfg.DataDir)
	}
	if cfg.MaxConcurrentJobs != 2 {
		t.Fatalf("MaxConcurrentJobs = %d, want 2", cfg.MaxConcurrentJobs)
	}
	if cfg.MaxFileSizeBytes != 500*1024*1024 {
		t.Fatalf("MaxFileSizeBytes = %d, want 524288000", cfg.MaxFileSizeBytes)
	}
	if cfg.JobTimeout != 30*time.Minute {
		t.Fatalf("JobTimeout = %s, want 30m", cfg.JobTimeout)
	}
	if cfg.JobRetention != 24*time.Hour {
		t.Fatalf("JobRetention = %s, want 24h", cfg.JobRetention)
	}
}

func TestLoadUsesEnvironmentOverrides(t *testing.T) {
	t.Setenv("PORT", "9000")
	t.Setenv("DATA_DIR", "D:\\tmp\\downloads")
	t.Setenv("MAX_CONCURRENT_JOBS", "5")
	t.Setenv("MAX_FILE_SIZE_MB", "12")
	t.Setenv("JOB_TIMEOUT_SECONDS", "60")
	t.Setenv("JOB_RETENTION_HOURS", "2")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Port != "9000" || cfg.DataDir != "D:\\tmp\\downloads" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if cfg.MaxConcurrentJobs != 5 {
		t.Fatalf("MaxConcurrentJobs = %d, want 5", cfg.MaxConcurrentJobs)
	}
	if cfg.MaxFileSizeBytes != 12*1024*1024 {
		t.Fatalf("MaxFileSizeBytes = %d, want 12582912", cfg.MaxFileSizeBytes)
	}
	if cfg.JobTimeout != time.Minute {
		t.Fatalf("JobTimeout = %s, want 1m", cfg.JobTimeout)
	}
	if cfg.JobRetention != 2*time.Hour {
		t.Fatalf("JobRetention = %s, want 2h", cfg.JobRetention)
	}
}

func TestLoadRejectsInvalidNumericValues(t *testing.T) {
	t.Setenv("MAX_CONCURRENT_JOBS", "not-a-number")

	_, err := Load()
	if err == nil {
		t.Fatal("Load() error = nil, want error")
	}
}
