// Command ollamon-hub is the aggregator. It polls every configured agent and
// serves a unified snapshot + Prometheus metrics. Pure Go (no CGO) — it never
// touches NVML itself, so it builds and ships as a static container.
package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"ollamon/internal/config"
	"ollamon/internal/hub"
)

// version is set at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	cfg, err := config.LoadHub()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	store := hub.NewStore(cfg.AgentURLs)
	poller := hub.NewPoller(
		store,
		cfg.AgentURLs,
		cfg.Secret,
		time.Duration(cfg.PollInterval)*time.Second,
		time.Duration(cfg.PollTimeout)*time.Second,
	)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go poller.Run(ctx)

	srv := hub.Build(cfg, store)
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	log.Printf("ollamon-hub %s listening on %s polling %d agents every %ds",
		version, cfg.ListenAddr, len(cfg.AgentURLs), cfg.PollInterval)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
