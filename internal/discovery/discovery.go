// Package discovery finds Ollama server sockets on the local host without any
// configuration. It reads the kernel's TCP listen table from /proc/net/tcp and
// /proc/net/tcp6, maps each listening socket back to the owning PID via that
// process's open file descriptors, and keeps the ones whose command line is an
// `ollama serve`. Each candidate is then probed over HTTP to confirm it answers
// the Ollama API.
//
// Reading another user's /proc/<pid>/fd requires the agent to run as root (or as
// the same user as the Ollama processes); the systemd unit ships with root.
package discovery

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// tcpListenState is the hex value the kernel uses for a socket in LISTEN.
const tcpListenState = "0A"

// Candidate is a discovered local listening socket believed to be Ollama.
type Candidate struct {
	Port int
	PID  int
	Cmd  string
}

// listenInodes returns a map of socket inode -> listen port, parsed from the
// given /proc/net/tcp* file. Malformed lines are skipped.
func listenInodes(path string) map[uint64]int {
	out := map[uint64]int{}
	f, err := os.Open(path)
	if err != nil {
		return out
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Scan() // header
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 10 {
			continue
		}
		if fields[3] != tcpListenState {
			continue
		}
		port, ok := parseHexPort(fields[1])
		if !ok {
			continue
		}
		inode, err := strconv.ParseUint(fields[9], 10, 64)
		if err != nil {
			continue
		}
		out[inode] = port
	}
	return out
}

// parseHexPort extracts the port from a "HEXIP:HEXPORT" /proc local_address.
func parseHexPort(addr string) (int, bool) {
	i := strings.LastIndexByte(addr, ':')
	if i < 0 {
		return 0, false
	}
	p, err := strconv.ParseUint(addr[i+1:], 16, 32)
	if err != nil {
		return 0, false
	}
	return int(p), true
}

// Discover returns the set of confirmed-by-/proc Ollama listen ports on this
// host. It does not perform the HTTP probe — that is the ollama client's job —
// so this package stays dependency-free and unit-testable.
func Discover() []Candidate {
	inodes := listenInodes("/proc/net/tcp")
	for inode, port := range listenInodes("/proc/net/tcp6") {
		if _, ok := inodes[inode]; !ok {
			inodes[inode] = port
		}
	}
	if len(inodes) == 0 {
		return nil
	}

	seen := map[int]bool{} // dedupe by port
	var out []Candidate

	procs, _ := os.ReadDir("/proc")
	for _, p := range procs {
		pid, err := strconv.Atoi(p.Name())
		if err != nil {
			continue // not a PID dir
		}
		cmd := readCmdline(pid)
		if !isOllamaServe(cmd) {
			continue
		}
		for _, port := range pidPorts(pid, inodes) {
			if seen[port] {
				continue
			}
			seen[port] = true
			out = append(out, Candidate{Port: port, PID: pid, Cmd: cmd})
		}
	}
	return out
}

// pidPorts returns the listen ports owned by pid, by matching its fd socket
// inodes against the kernel listen table.
func pidPorts(pid int, inodes map[uint64]int) []int {
	fdDir := filepath.Join("/proc", strconv.Itoa(pid), "fd")
	entries, err := os.ReadDir(fdDir)
	if err != nil {
		return nil
	}
	var ports []int
	for _, e := range entries {
		link, err := os.Readlink(filepath.Join(fdDir, e.Name()))
		if err != nil {
			continue
		}
		// links look like "socket:[12345]"
		if !strings.HasPrefix(link, "socket:[") {
			continue
		}
		inode, err := strconv.ParseUint(link[8:len(link)-1], 10, 64)
		if err != nil {
			continue
		}
		if port, ok := inodes[inode]; ok {
			ports = append(ports, port)
		}
	}
	return ports
}

func readCmdline(pid int) string {
	b, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "cmdline"))
	if err != nil {
		return ""
	}
	// args are NUL-separated
	return strings.TrimSpace(strings.ReplaceAll(string(b), "\x00", " "))
}

// isOllamaServe reports whether a command line is an Ollama server process.
func isOllamaServe(cmd string) bool {
	if cmd == "" {
		return false
	}
	lc := strings.ToLower(cmd)
	if !strings.Contains(lc, "ollama") {
		return false
	}
	// `ollama serve` or the runner subprocess both count; the runner keeps the
	// model loaded but the listening socket belongs to `serve`.
	return strings.Contains(lc, "serve")
}
