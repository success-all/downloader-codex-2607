package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"

	"downloader-codex-2607/internal/jobs"
	"downloader-codex-2607/internal/urlguard"
)

type Submitter interface {
	Submit(id string) error
}

type Server struct {
	store     *jobs.Store
	submitter Submitter
}

type createJobRequest struct {
	URL     string `json:"url"`
	Format  string `json:"format"`
	Quality string `json:"quality"`
}

func New(store *jobs.Store, submitter Submitter) *Server {
	return &Server{store: store, submitter: submitter}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/healthz":
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	case r.Method == http.MethodPost && r.URL.Path == "/api/jobs":
		s.createJob(w, r)
	case strings.HasPrefix(r.URL.Path, "/api/jobs/"):
		s.jobRoute(w, r)
	default:
		writeError(w, http.StatusNotFound, "not_found", "resource not found")
	}
}

func (s *Server) createJob(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var req createJobRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}

	if err := urlguard.Validate(req.URL); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_url", err.Error())
		return
	}

	format := normalizeFormat(req.Format)
	quality := req.Quality
	if quality == "" {
		quality = "best"
	}

	job := s.store.Create(req.URL, format, quality)
	if err := s.submitter.Submit(job.ID); err != nil {
		_ = s.store.MarkFailed(job.ID, "queue_full", err.Error())
		writeError(w, http.StatusServiceUnavailable, "queue_full", "worker queue is full")
		return
	}

	writeJSON(w, http.StatusAccepted, map[string]string{
		"jobId":  job.ID,
		"status": string(job.Status),
	})
}

func (s *Server) jobRoute(w http.ResponseWriter, r *http.Request) {
	id, wantsFile := parseJobPath(r.URL.Path)
	if id == "" {
		writeError(w, http.StatusNotFound, "not_found", "resource not found")
		return
	}

	if wantsFile {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
			return
		}
		s.downloadFile(w, r, id)
		return
	}

	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}

	job, ok := s.store.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "job not found")
		return
	}
	writeJSON(w, http.StatusOK, job)
}

func (s *Server) downloadFile(w http.ResponseWriter, r *http.Request, id string) {
	job, ok := s.store.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "job not found")
		return
	}
	if job.Status != jobs.StatusSucceeded {
		writeError(w, http.StatusConflict, "not_ready", "job has not completed")
		return
	}
	if job.OutputPath == "" {
		writeError(w, http.StatusNotFound, "not_found", "output file not found")
		return
	}

	file, err := os.Open(job.OutputPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			writeError(w, http.StatusNotFound, "not_found", "output file not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "could not open output file")
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "could not stat output file")
		return
	}
	if job.ContentType != "" {
		w.Header().Set("Content-Type", job.ContentType)
	}
	w.Header().Set("Content-Disposition", `attachment; filename="`+job.Filename+`"`)
	http.ServeContent(w, r, job.Filename, info.ModTime(), file)
}

func parseJobPath(path string) (string, bool) {
	rest := strings.TrimPrefix(path, "/api/jobs/")
	if rest == path || rest == "" {
		return "", false
	}
	if strings.HasSuffix(rest, "/file") {
		id := strings.TrimSuffix(rest, "/file")
		if strings.Contains(id, "/") {
			return "", false
		}
		return id, true
	}
	if strings.Contains(rest, "/") {
		return "", false
	}
	return rest, false
}

func normalizeFormat(format string) string {
	switch format {
	case "webm", "mkv", "mp4":
		return format
	default:
		return "mp4"
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{
		"errorCode": code,
		"message":   message,
	})
}
