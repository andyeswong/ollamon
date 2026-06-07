package hub

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"ollamon/pkg/types"
)

// Poller periodically fetches /snapshot from each agent into the Store.
type Poller struct {
	store    *Store
	urls     []string
	secret   string
	interval time.Duration
	client   *http.Client
}

// NewPoller builds a Poller. perRequest is the timeout per agent request.
func NewPoller(store *Store, urls []string, secret string, interval, perRequest time.Duration) *Poller {
	return &Poller{
		store:    store,
		urls:     urls,
		secret:   secret,
		interval: interval,
		client:   &http.Client{Timeout: perRequest},
	}
}

// Run polls once immediately, then on every tick until ctx is cancelled.
func (p *Poller) Run(ctx context.Context) {
	p.pollAll(ctx)
	t := time.NewTicker(p.interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			p.pollAll(ctx)
		}
	}
}

func (p *Poller) pollAll(ctx context.Context) {
	var wg sync.WaitGroup
	for _, u := range p.urls {
		wg.Add(1)
		go func(u string) {
			defer wg.Done()
			snap, err := p.fetch(ctx, u)
			if err != nil {
				p.store.Fail(u, err.Error())
				log.Printf("poll %s failed: %v", u, err)
				return
			}
			p.store.Update(u, snap)
		}(u)
	}
	wg.Wait()
}

func (p *Poller) fetch(ctx context.Context, baseURL string) (types.HostSnapshot, error) {
	var snap types.HostSnapshot
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/snapshot", nil)
	if err != nil {
		return snap, err
	}
	if p.secret != "" {
		req.Header.Set("X-Secret", p.secret)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return snap, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return snap, fmt.Errorf("status %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(&snap); err != nil {
		return snap, err
	}
	return snap, nil
}
