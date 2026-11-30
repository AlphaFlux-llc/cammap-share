package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
)

// MaxShareBytes is the largest map a share may carry: 256 KB. That is
// generous for a camera map and far too small for photo data, which
// is one of the ways the no-photo-hosting rule holds in practice.
const MaxShareBytes = 256 * 1024

// createPerMinute is the per-IP share creation limit.
const createPerMinute = 30

// Server is the HTTP face of the service: create a share, read a
// share, health. There is deliberately nothing else: no listing, no
// search, no update, no delete, no accounts.
type Server struct {
	cfg     Config
	store   *Store
	creates *Limiter
}

// NewServer wires a Server over an opened store.
func NewServer(cfg Config, store *Store) *Server {
	return &Server{
		cfg:     cfg,
		store:   store,
		creates: NewLimiter(createPerMinute, time.Minute),
	}
}

// Handler returns the routes. The service is mounted behind a prefix
// stripper, so it serves clean paths: /shares, /shares/{token},
// /health.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /shares", s.handleCreate)
	mux.HandleFunc("GET /shares/{token}", s.handleGet)
	mux.HandleFunc("GET /health", s.handleHealth)
	return mux
}

// handleCreate stores one map JSON object as a new share.
func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.SharesOpen {
		diag.Info("create refused", "reason", "shares closed")
		writeError(w, http.StatusForbidden, "share creation is closed")
		return
	}
	if !s.creates.Allow(clientIP(r)) {
		diag.Info("create refused", "reason", "rate limited")
		writeError(w, http.StatusTooManyRequests, "too many shares created; wait a minute")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxShareBytes))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			diag.Info("create refused", "reason", "body too large")
			writeError(w, http.StatusRequestEntityTooLarge, "map is larger than 256 KB")
			return
		}
		diag.Info("create refused", "reason", "body read failed")
		writeError(w, http.StatusBadRequest, "could not read the request body")
		return
	}
	if !isJSONObject(body) {
		diag.Info("create refused", "reason", "not a JSON object", "bytes", len(body))
		writeError(w, http.StatusBadRequest, "body must be one map as a JSON object")
		return
	}
	token, err := s.store.Create(body)
	if err != nil {
		diag.Error("create failed", "reason", err.Error(), "bytes", len(body))
		writeError(w, http.StatusInternalServerError, "could not store the share")
		return
	}
	diag.Info("share created", "bytes", len(body), "shares", s.store.Count())
	writeJSON(w, http.StatusCreated, map[string]string{
		"id":  token,
		"url": "/cammap-share/shares/" + token,
	})
}

// handleGet returns the exact stored bytes for one share.
func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	body, err := s.store.Get(r.PathValue("token"))
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "share not found")
		return
	}
	if err != nil {
		diag.Error("read failed", "reason", err.Error())
		writeError(w, http.StatusInternalServerError, "could not read the share")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

// handleHealth reports the service identity and the share count.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"service": ServiceName,
		"version": Version,
		"shares":  s.store.Count(),
	})
}

// isJSONObject reports whether body is exactly one JSON object:
// valid JSON, an object at the top, nothing after it.
func isJSONObject(body []byte) bool {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return false
	}
	var obj map[string]json.RawMessage
	return json.Unmarshal(trimmed, &obj) == nil
}

// writeJSON sends a small JSON answer.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError sends a plain JSON error.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
