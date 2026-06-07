// Package types holds the data structures shared between the ollamon agent (one
// per GPU host) and the hub (the aggregator). Keeping them in pkg/ lets external
// consumers decode the JSON API without importing internal packages.
package types

import "time"

// Instance describes a single discovered Ollama server socket on a host.
type Instance struct {
	// Addr is the host:port the agent probes locally (always 127.0.0.1:<port>).
	Addr string `json:"addr"`
	// Port is the TCP listen port the Ollama process bound.
	Port int `json:"port"`
	// PID of the `ollama serve` process backing this socket (0 if unknown).
	PID int `json:"pid"`
	// Version reported by GET /api/version ("" if the probe failed).
	Version string `json:"version"`
	// Healthy is true when the last probe succeeded.
	Healthy bool `json:"healthy"`
	// Running are the models currently loaded in memory (ollama ps / /api/ps).
	Running []RunningModel `json:"running"`
	// Models are the models available on disk (ollama ls / /api/tags).
	Models []Model `json:"models"`
	// Error carries the last probe error message, if any.
	Error string `json:"error,omitempty"`
}

// RunningModel mirrors an entry from Ollama's /api/ps response.
type RunningModel struct {
	Name      string    `json:"name"`
	Model     string    `json:"model"`
	Size      int64     `json:"size"`       // total bytes
	SizeVRAM  int64     `json:"size_vram"`  // bytes resident in VRAM
	ExpiresAt time.Time `json:"expires_at"` // keep-alive expiry
}

// Model mirrors an entry from Ollama's /api/tags response.
type Model struct {
	Name       string    `json:"name"`
	Size       int64     `json:"size"`
	ModifiedAt time.Time `json:"modified_at"`
	Family     string    `json:"family,omitempty"`
	Parameter  string    `json:"parameter_size,omitempty"`
	Quant      string    `json:"quantization_level,omitempty"`
}

// GPUStat is a single GPU snapshot, sourced from NVML on the agent.
type GPUStat struct {
	Index       int     `json:"index"`
	UUID        string  `json:"uuid"`
	Name        string  `json:"name"`
	UtilGPU     uint32  `json:"util_gpu"`     // percent
	UtilMemory  uint32  `json:"util_memory"`  // percent
	MemUsedMiB  uint64  `json:"mem_used_mib"`
	MemTotalMiB uint64  `json:"mem_total_mib"`
	PowerW      float64 `json:"power_w"`
	TempC       uint32  `json:"temp_c"`
	// ProcPIDs are the PIDs with compute contexts on this GPU (for correlating
	// an Ollama instance to the card it occupies).
	ProcPIDs []int `json:"proc_pids,omitempty"`
}

// HostSnapshot is the full picture for one host at a point in time. The agent
// serves it at /snapshot; the hub stores one per host.
type HostSnapshot struct {
	Host      string     `json:"host"`
	Timestamp time.Time  `json:"timestamp"`
	Instances []Instance `json:"instances"`
	GPUs      []GPUStat  `json:"gpus"`
	GPUError  string     `json:"gpu_error,omitempty"` // NVML unavailable, etc.
}

// AggregateSnapshot is the hub's unified view across every known host.
type AggregateSnapshot struct {
	Timestamp time.Time      `json:"timestamp"`
	Hosts     []HostSnapshot `json:"hosts"`
}
