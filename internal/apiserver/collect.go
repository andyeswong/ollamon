package apiserver

import (
	"context"
	"sort"
	"time"

	"ollamon/internal/discovery"
	"ollamon/internal/ollama"
	"ollamon/pkg/types"
)

// Collect builds a full HostSnapshot: discover Ollama sockets, probe each for
// version + loaded/on-disk models, and read GPU telemetry. Probes run
// concurrently; a slow or dead instance never blocks the others.
func (s *Server) Collect(ctx context.Context) types.HostSnapshot {
	snap := types.HostSnapshot{
		Host:      s.cfg.HostName,
		Timestamp: time.Now().UTC(),
	}

	cands := discovery.Discover()
	probeTimeout := time.Duration(s.cfg.ProbeTimeout) * time.Millisecond

	results := make([]types.Instance, len(cands))
	done := make(chan int, len(cands))
	for i, c := range cands {
		go func(i int, port, pid int) {
			results[i] = probe(ctx, port, pid, probeTimeout)
			done <- i
		}(i, c.Port, c.PID)
	}
	for range cands {
		<-done
	}
	// stable order by port for readable output
	sort.Slice(results, func(i, j int) bool { return results[i].Port < results[j].Port })
	snap.Instances = results

	if s.gpu != nil {
		gpus, err := s.gpu.Read()
		if err != nil {
			snap.GPUError = err.Error()
		} else {
			snap.GPUs = gpus
		}
	} else {
		snap.GPUError = "gpu collector unavailable"
	}
	return snap
}

func probe(ctx context.Context, port, pid int, timeout time.Duration) types.Instance {
	inst := types.Instance{
		Addr: "127.0.0.1",
		Port: port,
		PID:  pid,
	}
	cli := ollama.New(port, timeout)

	ver, err := cli.Version(ctx)
	if err != nil {
		inst.Error = err.Error()
		return inst
	}
	inst.Version = ver
	inst.Healthy = true

	if running, err := cli.Running(ctx); err == nil {
		inst.Running = running
	}
	if models, err := cli.Models(ctx); err == nil {
		inst.Models = models
	}
	return inst
}
