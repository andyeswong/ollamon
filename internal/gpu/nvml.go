// Package gpu reads per-GPU telemetry through NVIDIA's NVML library. It is the
// only part of ollamon that requires CGO; libnvidia-ml.so is loaded dynamically
// at runtime, so the agent still builds on machines without the driver — it just
// reports a GPUError at runtime instead.
package gpu

import (
	"fmt"

	"github.com/NVIDIA/go-nvml/pkg/nvml"

	"ollamon/pkg/types"
)

const mib = 1024 * 1024

// Collector wraps an initialized NVML session.
type Collector struct {
	ready bool
}

// NewCollector initializes NVML. If initialization fails (no driver, no
// library) it returns a Collector that yields an error from Read, never a panic.
func NewCollector() (*Collector, error) {
	if ret := nvml.Init(); ret != nvml.SUCCESS {
		return &Collector{ready: false}, fmt.Errorf("nvml init: %s", nvml.ErrorString(ret))
	}
	return &Collector{ready: true}, nil
}

// Close shuts NVML down. Safe to call when init failed.
func (c *Collector) Close() {
	if c != nil && c.ready {
		nvml.Shutdown()
	}
}

// Read returns one GPUStat per visible device.
func (c *Collector) Read() ([]types.GPUStat, error) {
	if c == nil || !c.ready {
		return nil, fmt.Errorf("nvml not initialized")
	}
	count, ret := nvml.DeviceGetCount()
	if ret != nvml.SUCCESS {
		return nil, fmt.Errorf("device count: %s", nvml.ErrorString(ret))
	}

	out := make([]types.GPUStat, 0, count)
	for i := 0; i < count; i++ {
		dev, ret := nvml.DeviceGetHandleByIndex(i)
		if ret != nvml.SUCCESS {
			continue
		}
		g := types.GPUStat{Index: i}
		if name, ret := dev.GetName(); ret == nvml.SUCCESS {
			g.Name = name
		}
		if uuid, ret := dev.GetUUID(); ret == nvml.SUCCESS {
			g.UUID = uuid
		}
		if mem, ret := dev.GetMemoryInfo(); ret == nvml.SUCCESS {
			g.MemUsedMiB = mem.Used / mib
			g.MemTotalMiB = mem.Total / mib
		}
		if util, ret := dev.GetUtilizationRates(); ret == nvml.SUCCESS {
			g.UtilGPU = util.Gpu
			g.UtilMemory = util.Memory
		}
		if mw, ret := dev.GetPowerUsage(); ret == nvml.SUCCESS {
			g.PowerW = float64(mw) / 1000.0
		}
		if t, ret := dev.GetTemperature(nvml.TEMPERATURE_GPU); ret == nvml.SUCCESS {
			g.TempC = t
		}
		if procs, ret := dev.GetComputeRunningProcesses(); ret == nvml.SUCCESS {
			for _, p := range procs {
				g.ProcPIDs = append(g.ProcPIDs, int(p.Pid))
			}
		}
		out = append(out, g)
	}
	return out, nil
}
