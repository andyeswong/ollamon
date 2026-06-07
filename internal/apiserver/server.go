// Package apiserver is the ollamon agent's HTTP layer. It exposes the discovered
// Ollama instances and GPU telemetry as JSON and Prometheus metrics. Dependencies
// (config + GPU collector) are injected into the Server struct rather than living
// in package globals, matching the TunAPI handlers convention.
package apiserver

import (
	"net/http"
	"time"

	"ollamon/internal/config"
	"ollamon/internal/gpu"
	"ollamon/internal/middleware"
)

// Server bundles the agent dependencies.
type Server struct {
	cfg config.AgentConfig
	gpu *gpu.Collector
}

// Build wires config + GPU collector into a ready-to-run *http.Server.
// A nil collector is allowed (GPU telemetry is then reported as unavailable).
func Build(cfg config.AgentConfig, collector *gpu.Collector) *http.Server {
	s := &Server{cfg: cfg, gpu: collector}
	return &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           s.router(),
		ReadTimeout:       15 * time.Second,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

func (s *Server) router() *http.ServeMux {
	mux := http.NewServeMux()
	auth := middleware.RequireSecret(s.cfg.Secret)

	// Public — liveness + self-describing schema.
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/schema", s.handleSchema)

	// Protected (no-op when secret is empty) — telemetry.
	mux.HandleFunc("/snapshot", auth(s.handleSnapshot))
	mux.HandleFunc("/instances", auth(s.handleInstances))
	mux.HandleFunc("/gpu", auth(s.handleGPU))
	mux.HandleFunc("/metrics", auth(s.handleMetrics))
	return mux
}
