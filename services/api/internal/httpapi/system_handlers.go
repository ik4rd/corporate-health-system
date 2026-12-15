package httpapi

import (
	"context"
	"net/http"
	"time"
)

type healthResponse struct {
	Status string `json:"status"`
}

type readyResponse struct {
	Status       string            `json:"status"`
	Dependencies map[string]string `json:"dependencies"`
}

type metaResponse struct {
	Version       string      `json:"version"`
	Models        []modelInfo `json:"models"`
	MinCohortSize int         `json:"min_cohort_size"`
	DemoMode      bool        `json:"demo_mode"`
	Currency      string      `json:"currency"`
	Language      string      `json:"language"`
}

type modelInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	dependencies := map[string]string{"database": "ok"}
	status := http.StatusOK
	if err := s.store.Ping(ctx); err != nil {
		dependencies["database"] = "unavailable"
		status = http.StatusServiceUnavailable
	}

	overall := "ok"
	if status != http.StatusOK {
		overall = "degraded"
	}

	writeJSON(w, status, readyResponse{Status: overall, Dependencies: dependencies})
}

func (s *Server) handleMeta(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, metaResponse{
		Version:       "0.1.0",
		Models:        []modelInfo{{Name: "FINDRISC", Version: "findrisc-v1"}},
		MinCohortSize: s.cfg.MinCohortSize,
		DemoMode:      s.cfg.DemoMode,
		Currency:      "RUB",
		Language:      "ru",
	})
}
