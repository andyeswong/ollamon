package hub

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"ollamon/internal/config"
	"ollamon/internal/middleware"
)

// Server serves the aggregated view. The Store is kept fresh by a Poller.
type Server struct {
	cfg   config.HubConfig
	store *Store
}

// Build wires the hub HTTP server. The caller is responsible for starting the
// Poller that feeds the Store.
func Build(cfg config.HubConfig, store *Store) *http.Server {
	s := &Server{cfg: cfg, store: store}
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

	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/schema", s.handleSchema)
	mux.HandleFunc("/snapshot", auth(s.handleSnapshot))
	mux.HandleFunc("/metrics", auth(s.handleMetrics))
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"agents": len(s.cfg.AgentURLs),
	})
}

func (s *Server) handleSchema(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"service": "ollamon-hub",
		"agents":  s.cfg.AgentURLs,
		"endpoints": map[string]string{
			"/health":   "liveness",
			"/schema":   "this document",
			"/snapshot": "aggregated snapshot across all agents",
			"/metrics":  "prometheus text exposition (all hosts)",
		},
	})
}

func (s *Server) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Aggregate())
}

// handleMetrics flattens every host's telemetry into one Prometheus exposition.
func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	agg := s.store.Aggregate()
	var b strings.Builder

	b.WriteString("# HELP ollamon_instance_up Ollama instance reachable (1) or not (0).\n")
	b.WriteString("# TYPE ollamon_instance_up gauge\n")
	for _, h := range agg.Hosts {
		host := sanitize(h.Host)
		for _, in := range h.Instances {
			up := 0
			if in.Healthy {
				up = 1
			}
			fmt.Fprintf(&b, "ollamon_instance_up{host=%q,port=\"%d\"} %d\n", host, in.Port, up)
		}
	}

	b.WriteString("# HELP ollamon_gpu_util_percent GPU utilization percent.\n")
	b.WriteString("# TYPE ollamon_gpu_util_percent gauge\n")
	for _, h := range agg.Hosts {
		host := sanitize(h.Host)
		for _, g := range h.GPUs {
			fmt.Fprintf(&b, "ollamon_gpu_util_percent{host=%q,index=\"%d\"} %d\n", host, g.Index, g.UtilGPU)
		}
	}

	b.WriteString("# HELP ollamon_gpu_mem_used_mib GPU memory used in MiB.\n")
	b.WriteString("# TYPE ollamon_gpu_mem_used_mib gauge\n")
	for _, h := range agg.Hosts {
		host := sanitize(h.Host)
		for _, g := range h.GPUs {
			fmt.Fprintf(&b, "ollamon_gpu_mem_used_mib{host=%q,index=\"%d\"} %d\n", host, g.Index, g.MemUsedMiB)
		}
	}

	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(b.String()))
}

func sanitize(s string) string {
	return strings.NewReplacer("\"", "", "\n", "", "\\", "").Replace(s)
}
