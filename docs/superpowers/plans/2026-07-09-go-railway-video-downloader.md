# Go Railway Video Downloader Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a Railway-deployable Go MVP for URL-based video download jobs using yt-dlp and ffmpeg.

**Architecture:** A single Go HTTP service exposes job APIs, stores state in memory for the MVP, runs a bounded worker pool, executes yt-dlp as a subprocess, and stores output under a configurable data directory. The code keeps queue, validation, downloader, storage, and HTTP concerns separated so PostgreSQL/Redis/S3 can be added later without rewriting the API.

**Tech Stack:** Go 1.22+, Go standard library HTTP router, standard library subprocess/file streaming, Docker, yt-dlp, ffmpeg.

---

### Task 1: Project Scaffold and Config

**Files:**
- Create: `go.mod`
- Create: `cmd/server/main.go`
- Create: `internal/config/config.go`
- Test: `internal/config/config_test.go`

- [x] **Step 1: Write failing config tests**

Expected behavior: config reads defaults, honors environment overrides, and parses invalid numeric values as errors.

- [x] **Step 2: Run tests and verify failure**

Run: `go test ./internal/config`

- [x] **Step 3: Implement config loader**

Implement `config.Load()` with `PORT`, `DATA_DIR`, `MAX_CONCURRENT_JOBS`, `MAX_FILE_SIZE_MB`, `JOB_TIMEOUT_SECONDS`, and `JOB_RETENTION_HOURS`.

- [x] **Step 4: Verify tests pass**

Run: `go test ./internal/config`

### Task 2: URL Validation

**Files:**
- Create: `internal/urlguard/urlguard.go`
- Test: `internal/urlguard/urlguard_test.go`

- [x] **Step 1: Write failing URL guard tests**

Expected behavior: allow only HTTP/HTTPS public hosts and reject localhost, loopback, private IPs, invalid URLs, and unsupported schemes.

- [x] **Step 2: Run tests and verify failure**

Run: `go test ./internal/urlguard`

- [x] **Step 3: Implement URL validation**

Use `net/url`, `net/netip`, and hostname checks. Do not perform network calls.

- [x] **Step 4: Verify tests pass**

Run: `go test ./internal/urlguard`

### Task 3: Job Store and State Transitions

**Files:**
- Create: `internal/jobs/jobs.go`
- Test: `internal/jobs/jobs_test.go`

- [x] **Step 1: Write failing job store tests**

Expected behavior: create queued jobs, transition to running/succeeded/failed, reject invalid transitions, and return copies safely.

- [x] **Step 2: Run tests and verify failure**

Run: `go test ./internal/jobs`

- [x] **Step 3: Implement in-memory store**

Implement mutex-protected store, job model, statuses, failure fields, file path fields, and transition methods.

- [x] **Step 4: Verify tests pass**

Run: `go test ./internal/jobs`

### Task 4: Downloader Wrapper

**Files:**
- Create: `internal/downloader/downloader.go`
- Test: `internal/downloader/downloader_test.go`

- [x] **Step 1: Write failing downloader tests**

Expected behavior: create isolated job directories, pass safe argv to a command runner, reject oversized outputs, and map command errors.

- [x] **Step 2: Run tests and verify failure**

Run: `go test ./internal/downloader`

- [x] **Step 3: Implement downloader**

Use dependency-injected runner for testability. Production runner uses `exec.CommandContext`.

- [x] **Step 4: Verify tests pass**

Run: `go test ./internal/downloader`

### Task 5: Worker Pool

**Files:**
- Create: `internal/worker/worker.go`
- Test: `internal/worker/worker_test.go`

- [x] **Step 1: Write failing worker tests**

Expected behavior: submitted jobs move from queued to running to succeeded/failed and concurrency is bounded.

- [x] **Step 2: Run tests and verify failure**

Run: `go test ./internal/worker`

- [x] **Step 3: Implement worker pool**

Implement `Start`, `Submit`, and `Shutdown` with context-aware workers.

- [x] **Step 4: Verify tests pass**

Run: `go test ./internal/worker`

### Task 6: HTTP API

**Files:**
- Create: `internal/httpapi/server.go`
- Test: `internal/httpapi/server_test.go`
- Modify: `cmd/server/main.go`

- [x] **Step 1: Write failing API tests**

Expected behavior: `POST /api/jobs`, `GET /api/jobs/{id}`, `GET /api/jobs/{id}/file`, and `GET /healthz`.

- [x] **Step 2: Run tests and verify failure**

Run: `go test ./internal/httpapi`

- [x] **Step 3: Implement API handlers**

Validate input, create jobs, submit to worker, return JSON, and stream completed files.

- [x] **Step 4: Verify tests pass**

Run: `go test ./internal/httpapi`

### Task 7: Railway Deployment Files

**Files:**
- Create: `Dockerfile`
- Create: `.dockerignore`
- Create: `.env.example`
- Create: `README.md`

- [x] **Step 1: Add deployment files**

Dockerfile installs Go binary, yt-dlp, ffmpeg, ffprobe, and CA certificates.

- [x] **Step 2: Verify build/test**

Run: `go test ./...`
Run: `go test ./... && go build ./cmd/server`


