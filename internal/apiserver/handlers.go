package apiserver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"host":   s.cfg.HostName,
		"gpu":    s.gpu != nil,
	})
}

func (s *Server) handleSchema(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"service": "ollamon-agent",
		"host":    s.cfg.HostName,
		"endpoints": map[string]string{
			"/health":    "liveness + capabilities",
			"/schema":    "this document",
			"/snapshot":  "full host snapshot (instances + gpus)",
			"/instances": "discovered ollama instances only",
			"/gpu":       "gpu telemetry only",
			"/metrics":   "prometheus text exposition",
		},
	})
}

func (s *Server) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.Collect(r.Context()))
}

func (s *Server) handleInstances(w http.ResponseWriter, r *http.Request) {
	snap := s.Collect(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"host":      snap.Host,
		"timestamp": snap.Timestamp,
		"instances": snap.Instances,
	})
}

func (s *Server) handleGPU(w http.ResponseWriter, r *http.Request) {
	snap := s.Collect(r.Context())
	out := map[string]any{
		"host":      snap.Host,
		"timestamp": snap.Timestamp,
		"gpus":      snap.GPUs,
	}
	if snap.GPUError != "" {
		out["error"] = snap.GPUError
	}
	writeJSON(w, http.StatusOK, out)
}

// handleMetrics renders a minimal Prometheus exposition without pulling in the
// client_golang dependency — keeping the binary lean per project convention.
func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	snap := s.Collect(r.Context())
	host := sanitize(snap.Host)
	var b strings.Builder

	b.WriteString("# HELP ollamon_instance_up Ollama instance reachable (1) or not (0).\n")
	b.WriteString("# TYPE ollamon_instance_up gauge\n")
	for _, in := range snap.Instances {
		up := 0
		if in.Healthy {
			up = 1
		}
		fmt.Fprintf(&b, "ollamon_instance_up{host=%q,port=\"%d\",pid=\"%d\"} %d\n", host, in.Port, in.PID, up)
	}

	b.WriteString("# HELP ollamon_instance_loaded_models Models currently loaded in memory.\n")
	b.WriteString("# TYPE ollamon_instance_loaded_models gauge\n")
	for _, in := range snap.Instances {
		fmt.Fprintf(&b, "ollamon_instance_loaded_models{host=%q,port=\"%d\"} %d\n", host, in.Port, len(in.Running))
	}

	b.WriteString("# HELP ollamon_gpu_util_percent GPU utilization percent.\n")
	b.WriteString("# TYPE ollamon_gpu_util_percent gauge\n")
	for _, g := range snap.GPUs {
		fmt.Fprintf(&b, "ollamon_gpu_util_percent{host=%q,index=\"%d\",uuid=%q} %d\n", host, g.Index, g.UUID, g.UtilGPU)
	}

	b.WriteString("# HELP ollamon_gpu_mem_used_mib GPU memory used in MiB.\n")
	b.WriteString("# TYPE ollamon_gpu_mem_used_mib gauge\n")
	for _, g := range snap.GPUs {
		fmt.Fprintf(&b, "ollamon_gpu_mem_used_mib{host=%q,index=\"%d\"} %d\n", host, g.Index, g.MemUsedMiB)
	}

	b.WriteString("# HELP ollamon_gpu_power_watts GPU power draw in watts.\n")
	b.WriteString("# TYPE ollamon_gpu_power_watts gauge\n")
	for _, g := range snap.GPUs {
		fmt.Fprintf(&b, "ollamon_gpu_power_watts{host=%q,index=\"%d\"} %.2f\n", host, g.Index, g.PowerW)
	}

	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(b.String()))
}

// sanitize strips characters that would break a Prometheus label value.
func sanitize(s string) string {
	return strings.NewReplacer("\"", "", "\n", "", "\\", "").Replace(s)
}
