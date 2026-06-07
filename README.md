# ollamon

Open-source Go monitor for **Ollama** fleets. Auto-discovers every `ollama serve`
socket on a host straight from the kernel (`/proc`), reads it via the Ollama HTTP
API (`ollama ps` / `ollama ls` equivalents), pulls GPU telemetry through **NVML**,
and publishes it all as JSON + Prometheus metrics.

No config files to maintain, no shelling out to the `ollama` CLI or `nvidia-smi`:
the agent talks to the sockets and the NVIDIA library directly.

## Architecture

```
  GPU host (bare metal)                         anywhere
  ┌────────────────────────────┐                ┌─────────────────────┐
  │ ollamon-agent (CGO/NVML)    │   poll /snapshot │ ollamon-hub         │
  │  ├─ discovery (/proc scan)  │◄───────────────│  ├─ poller          │
  │  ├─ ollama client (HTTP)    │                │  ├─ store (cache)   │
  │  ├─ gpu (NVML)              │                │  └─ unified API     │
  │  └─ api (:9909)             │                │      (:9910)        │
  └────────────────────────────┘                └─────────────────────┘
        one per GPU box                          single aggregator
```

- **agent** — one per GPU host. Requires CGO (NVML) + root (to read other
  processes' socket fds in `/proc`). Ships as a systemd binary on bare metal.
- **hub** — optional aggregator. Pure Go, no CGO; runs as a static container.

## Auto-discovery

1. Parse `/proc/net/tcp` + `/proc/net/tcp6` for sockets in `LISTEN`.
2. Map each listening socket inode back to its PID via `/proc/<pid>/fd`.
3. Keep PIDs whose `cmdline` is an `ollama serve`.
4. Probe `GET /api/version` on each to confirm it answers the Ollama API.

Finds every instance — e.g. 6 single-GPU servers on ports 11440-11445 plus
multi-GPU boxes — with zero configuration.

## API

Both binaries expose:

| Endpoint     | Description                              |
|--------------|------------------------------------------|
| `/health`    | liveness + capabilities                  |
| `/schema`    | self-describing endpoint list            |
| `/snapshot`  | full snapshot (instances + GPUs)         |
| `/metrics`   | Prometheus text exposition               |

Agent-only: `/instances`, `/gpu`.

Optional auth via `OLLAMON_SECRET` (`X-Secret` header or `?secret=`); empty
disables it for trusted/Tailscale-only networks.

## Build

```sh
make            # builds bin/ollamon-agent (CGO) + bin/ollamon-hub (pure Go)
make test
```

## Run

**Agent** (on each GPU box):

```sh
sudo cp bin/ollamon-agent /usr/local/bin/
sudo mkdir -p /etc/ollamon && sudo cp systemd/agent.env.example /etc/ollamon/agent.env
sudo cp systemd/ollamon-agent.service /etc/systemd/system/
sudo systemctl enable --now ollamon-agent
```

**Hub** (anywhere):

```sh
docker build -f Dockerfile.hub -t ollamon-hub .
docker run -d -p 9910:9910 \
  -e OLLAMON_AGENTS=http://las-gpu0:9909,http://las-gpu6:9909 \
  ollamon-hub
```

## Configuration

See `systemd/agent.env.example` and `systemd/hub.env.example`. All config is
env-driven.

## Notes

- `libnvidia-ml.so` is loaded dynamically at runtime; the agent still builds and
  runs on hosts without a GPU (it reports `gpu_error` instead of crashing).
- The hub preserves the last good snapshot when an agent goes briefly unreachable.
