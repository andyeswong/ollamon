// Package config loads and validates ollamon configuration from the environment
// (and an optional .env file in the working directory). Both binaries — the
// agent and the hub — get their own loader, mirroring the TunAPI convention of
// a single env-driven config with an explicit validate() step.
package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// AgentConfig holds runtime configuration for the per-host ollamon agent.
type AgentConfig struct {
	ListenAddr  string // host:port the agent API binds (e.g. :9909)
	HostName    string // logical name for this host in snapshots
	Secret      string // optional shared secret; "" disables auth
	ScanCIDR    bool   // reserved: also probe a port range (future)
	ProbeTimeout int   // ms per Ollama probe
}

// HubConfig holds runtime configuration for the ollamon hub (aggregator).
type HubConfig struct {
	ListenAddr   string   // host:port the hub API binds
	Secret       string   // optional shared secret presented to agents + clients
	AgentURLs    []string // agent base URLs to poll, e.g. http://las-gpu0:9909
	PollInterval int      // seconds between polls
	PollTimeout  int      // seconds per agent request
}

// LoadAgent reads the agent configuration from the environment.
func LoadAgent() (AgentConfig, error) {
	_ = godotenv.Load()

	host, _ := os.Hostname()
	c := AgentConfig{
		ListenAddr:   envOr("OLLAMON_LISTEN", ":9909"),
		HostName:     envOr("OLLAMON_HOST", host),
		Secret:       os.Getenv("OLLAMON_SECRET"),
		ProbeTimeout: envIntOr("OLLAMON_PROBE_TIMEOUT_MS", 1500),
	}
	if err := c.validate(); err != nil {
		return c, err
	}
	return c, nil
}

func (c AgentConfig) validate() error {
	if strings.TrimSpace(c.ListenAddr) == "" {
		return fmt.Errorf("OLLAMON_LISTEN is required")
	}
	if c.ProbeTimeout <= 0 {
		return fmt.Errorf("OLLAMON_PROBE_TIMEOUT_MS must be > 0")
	}
	return nil
}

// LoadHub reads the hub configuration from the environment.
func LoadHub() (HubConfig, error) {
	_ = godotenv.Load()

	c := HubConfig{
		ListenAddr:   envOr("OLLAMON_LISTEN", ":9910"),
		Secret:       os.Getenv("OLLAMON_SECRET"),
		AgentURLs:    splitCSV(os.Getenv("OLLAMON_AGENTS")),
		PollInterval: envIntOr("OLLAMON_POLL_INTERVAL", 15),
		PollTimeout:  envIntOr("OLLAMON_POLL_TIMEOUT", 5),
	}
	if err := c.validate(); err != nil {
		return c, err
	}
	return c, nil
}

func (c HubConfig) validate() error {
	if strings.TrimSpace(c.ListenAddr) == "" {
		return fmt.Errorf("OLLAMON_LISTEN is required")
	}
	if len(c.AgentURLs) == 0 {
		return fmt.Errorf("OLLAMON_AGENTS is required (comma-separated agent base URLs)")
	}
	if c.PollInterval <= 0 {
		return fmt.Errorf("OLLAMON_POLL_INTERVAL must be > 0")
	}
	return nil
}

func envOr(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func envIntOr(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	var n int
	if _, err := fmt.Sscanf(v, "%d", &n); err != nil {
		return def
	}
	return n
}

func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, strings.TrimRight(t, "/"))
		}
	}
	return out
}
