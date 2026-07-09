# Go Railway Video Downloader Design

Date: 2026-07-09
Target: Railway-deployable Go MVP for authorized video download jobs.

## Purpose

Build a Go service that accepts a public video URL, creates an asynchronous job, runs yt-dlp and ffmpeg in a bounded worker pool, and exposes job status plus completed file download endpoints.

The service is intended only for content the requester owns or is authorized to download. It must not support DRM bypass, private content access, login/cookie scraping, or platform restriction circumvention.

## MVP Architecture

```text
Client
  -> Go HTTP API
  -> in-process bounded worker queue
  -> yt-dlp + ffmpeg subprocess
  -> Railway Volume mounted at /data
```

The MVP uses one Railway service and one Go process. It keeps the boundaries between API, validation, job state, downloader, and worker clear so PostgreSQL, Redis, and S3-compatible storage can be added later.

## Implementation Choice

The MVP uses the Go standard library `net/http` router instead of an external router. The API surface is small, and avoiding external dependencies makes Railway Docker builds more reproducible in restricted environments.

## Components

- `internal/config`: Reads Railway/runtime configuration from environment variables.
- `internal/urlguard`: Rejects invalid URLs, unsupported schemes, localhost, loopback, private IP, and link-local targets.
- `internal/jobs`: In-memory job store and state transitions.
- `internal/downloader`: Safe yt-dlp subprocess wrapper with allowlisted arguments and output size checks.
- `internal/worker`: Bounded worker pool that moves jobs from queued to running to succeeded or failed.
- `internal/httpapi`: JSON API and completed file streaming.
- `cmd/server`: Application wiring and graceful shutdown.

## API

```http
GET /healthz
POST /api/jobs
GET /api/jobs/{jobId}
GET /api/jobs/{jobId}/file
```

`POST /api/jobs` request:

```json
{
  "url": "https://example.com/video",
  "format": "mp4",
  "quality": "best"
}
```

## Runtime Configuration

```text
PORT=8080
DATA_DIR=/data
MAX_CONCURRENT_JOBS=2
MAX_FILE_SIZE_MB=500
JOB_TIMEOUT_SECONDS=1800
JOB_RETENTION_HOURS=24
```

## Railway Deployment

Railway should build from the root `Dockerfile`. The runtime image installs `yt-dlp`, `ffmpeg`, `ffprobe`, and CA certificates. For the MVP, mount a Railway Volume at `/data`.

Railway Volume is acceptable for a first version, but production scaling should move completed files to Cloudflare R2, S3, or another object store because service volumes constrain horizontal scaling.

## Security Rules

- Accept only `http` and `https` URLs.
- Reject localhost, loopback, private IP, link-local, multicast, and unspecified addresses.
- Never concatenate user input into a shell string.
- Pass yt-dlp arguments as an argv slice.
- Allow only server-selected yt-dlp options.
- Enforce job timeout, max file size, and bounded concurrency.

## Future Expansion

- Replace in-memory job state with PostgreSQL.
- Replace in-process queue with Redis or NATS.
- Replace Railway Volume output with S3/R2 object storage.
- Add signed download URLs, user accounts, quotas, and rate limiting.
