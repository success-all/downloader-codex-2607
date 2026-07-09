package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port              string
	DataDir           string
	MaxConcurrentJobs int
	MaxFileSizeBytes  int64
	JobTimeout        time.Duration
	JobRetention      time.Duration
}

func Load() (Config, error) {
	maxConcurrentJobs, err := intEnv("MAX_CONCURRENT_JOBS", 2)
	if err != nil {
		return Config{}, err
	}

	maxFileSizeMB, err := intEnv("MAX_FILE_SIZE_MB", 500)
	if err != nil {
		return Config{}, err
	}

	jobTimeoutSeconds, err := intEnv("JOB_TIMEOUT_SECONDS", 1800)
	if err != nil {
		return Config{}, err
	}

	jobRetentionHours, err := intEnv("JOB_RETENTION_HOURS", 24)
	if err != nil {
		return Config{}, err
	}

	return Config{
		Port:              stringEnv("PORT", "8080"),
		DataDir:           stringEnv("DATA_DIR", "/data"),
		MaxConcurrentJobs: maxConcurrentJobs,
		MaxFileSizeBytes:  int64(maxFileSizeMB) * 1024 * 1024,
		JobTimeout:        time.Duration(jobTimeoutSeconds) * time.Second,
		JobRetention:      time.Duration(jobRetentionHours) * time.Hour,
	}, nil
}

func stringEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func intEnv(key string, fallback int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}
	if parsed <= 0 {
		return 0, fmt.Errorf("%s must be positive", key)
	}
	return parsed, nil
}
