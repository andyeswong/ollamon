// Package hub is the ollamon aggregator: it polls every agent on an interval,
// caches their latest snapshot, and serves a unified view over HTTP.
package hub

import (
	"sort"
	"sync"
	"time"

	"ollamon/pkg/types"
)

// entry is a cached agent result plus its source URL and freshness.
type entry struct {
	url      string
	snap     types.HostSnapshot
	lastErr  string
	lastSeen time.Time
}

// Store is a concurrency-safe cache of the latest snapshot per agent URL.
type Store struct {
	mu      sync.RWMutex
	entries map[string]*entry
}

// NewStore creates an empty Store seeded with the known agent URLs.
func NewStore(urls []string) *Store {
	s := &Store{entries: make(map[string]*entry, len(urls))}
	for _, u := range urls {
		s.entries[u] = &entry{url: u}
	}
	return s
}

// Update records a successful poll result for an agent URL.
func (s *Store) Update(url string, snap types.HostSnapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e := s.entries[url]
	if e == nil {
		e = &entry{url: url}
		s.entries[url] = e
	}
	e.snap = snap
	e.lastErr = ""
	e.lastSeen = time.Now()
}

// Fail records a failed poll for an agent URL, preserving the last good snapshot.
func (s *Store) Fail(url, errMsg string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e := s.entries[url]
	if e == nil {
		e = &entry{url: url}
		s.entries[url] = e
	}
	e.lastErr = errMsg
}

// Aggregate returns the unified snapshot across all known agents, ordered by host.
func (s *Store) Aggregate() types.AggregateSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := types.AggregateSnapshot{Timestamp: time.Now().UTC()}
	for _, e := range s.entries {
		snap := e.snap
		if e.lastErr != "" && snap.GPUError == "" && len(snap.Instances) == 0 {
			snap.GPUError = "agent unreachable: " + e.lastErr
		}
		out.Hosts = append(out.Hosts, snap)
	}
	sort.Slice(out.Hosts, func(i, j int) bool { return out.Hosts[i].Host < out.Hosts[j].Host })
	return out
}
