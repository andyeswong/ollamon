// Command ollamon-agent runs on a GPU host. It auto-discovers local Ollama
// sockets, reads NVML GPU telemetry, and serves both over HTTP.
package main

import (
	"log"

	"ollamon/internal/apiserver"
	"ollamon/internal/config"
	"ollamon/internal/gpu"
)

// version is set at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	cfg, err := config.LoadAgent()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	// A missing GPU/driver is not fatal: the agent still reports Ollama
	// instances and surfaces the NVML error in snapshots.
	collector, err := gpu.NewCollector()
	if err != nil {
		log.Printf("warning: GPU telemetry disabled: %v", err)
	}
	defer collector.Close()

	srv := apiserver.Build(cfg, collector)
	log.Printf("ollamon-agent %s host=%s listening on %s", version, cfg.HostName, cfg.ListenAddr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
