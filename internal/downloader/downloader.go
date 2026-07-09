package downloader

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Config struct {
	DataDir          string
	MaxFileSizeBytes int64
}

type Request struct {
	JobID  string
	URL    string
	Format string
}

type Result struct {
	Path        string
	ContentType string
	SizeBytes   int64
}

type Runner interface {
	Run(ctx context.Context, name string, args ...string) error
}

type Downloader struct {
	cfg    Config
	runner Runner
}

type Error struct {
	ErrCode string
	Message string
	Err     error
}

func (e *Error) Error() string {
	if e.Err == nil {
		return e.Message
	}
	return e.Message + ": " + e.Err.Error()
}

func (e *Error) Unwrap() error {
	return e.Err
}

func Code(err error) string {
	var downloadErr *Error
	if errors.As(err, &downloadErr) {
		return downloadErr.ErrCode
	}
	return "internal_error"
}

func New(cfg Config, runner Runner) *Downloader {
	if runner == nil {
		runner = ExecRunner{}
	}
	return &Downloader{cfg: cfg, runner: runner}
}

func (d *Downloader) Download(ctx context.Context, req Request) (Result, error) {
	jobDir := filepath.Join(d.cfg.DataDir, "jobs", req.JobID)
	if err := os.MkdirAll(jobDir, 0o755); err != nil {
		return Result{}, &Error{ErrCode: "storage_failed", Message: "create job directory", Err: err}
	}

	outputTemplate := filepath.Join(jobDir, "output.%(ext)s")
	args := []string{
		"--no-playlist",
		"--restrict-filenames",
		"--merge-output-format", requestedFormat(req.Format),
		"-o", outputTemplate,
		req.URL,
	}

	if err := d.runner.Run(ctx, "yt-dlp", args...); err != nil {
		return Result{}, &Error{ErrCode: "download_failed", Message: "yt-dlp failed", Err: err}
	}

	result, err := d.findOutput(jobDir)
	if err != nil {
		return Result{}, err
	}
	return result, nil
}

func (d *Downloader) findOutput(jobDir string) (Result, error) {
	entries, err := os.ReadDir(jobDir)
	if err != nil {
		return Result{}, &Error{ErrCode: "storage_failed", Message: "read output directory", Err: err}
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), "output.") {
			continue
		}

		path := filepath.Join(jobDir, entry.Name())
		info, err := entry.Info()
		if err != nil {
			return Result{}, &Error{ErrCode: "storage_failed", Message: "stat output file", Err: err}
		}
		if d.cfg.MaxFileSizeBytes > 0 && info.Size() > d.cfg.MaxFileSizeBytes {
			return Result{}, &Error{ErrCode: "too_large", Message: "output file is larger than the configured limit"}
		}

		contentType := mime.TypeByExtension(filepath.Ext(path))
		if contentType == "" {
			contentType = "application/octet-stream"
		}

		return Result{Path: path, ContentType: contentType, SizeBytes: info.Size()}, nil
	}

	return Result{}, &Error{ErrCode: "download_failed", Message: "yt-dlp did not produce an output file"}
}

func requestedFormat(format string) string {
	if format == "" {
		return "mp4"
	}
	if format != "mp4" && format != "webm" && format != "mkv" {
		return "mp4"
	}
	return format
}

type ExecRunner struct{}

func (ExecRunner) Run(ctx context.Context, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}
