// Package ollama is a tiny client for the subset of the Ollama HTTP API that
// ollamon reports: version, loaded models (ollama ps) and on-disk models
// (ollama ls). It talks straight to the discovered socket — no shelling out to
// the ollama CLI.
package ollama

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"ollamon/pkg/types"
)

// Client probes a single Ollama instance reachable at BaseURL.
type Client struct {
	BaseURL string
	http    *http.Client
}

// New builds a Client for http://127.0.0.1:<port> with the given per-call timeout.
func New(port int, timeout time.Duration) *Client {
	return &Client{
		BaseURL: fmt.Sprintf("http://127.0.0.1:%d", port),
		http:    &http.Client{Timeout: timeout},
	}
}

func (c *Client) getJSON(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+path, nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: status %d", path, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// Version returns the server version string (and confirms the socket is Ollama).
func (c *Client) Version(ctx context.Context) (string, error) {
	var v struct {
		Version string `json:"version"`
	}
	if err := c.getJSON(ctx, "/api/version", &v); err != nil {
		return "", err
	}
	return v.Version, nil
}

// Running returns the models currently loaded in memory (/api/ps).
func (c *Client) Running(ctx context.Context) ([]types.RunningModel, error) {
	var r struct {
		Models []struct {
			Name      string    `json:"name"`
			Model     string    `json:"model"`
			Size      int64     `json:"size"`
			SizeVRAM  int64     `json:"size_vram"`
			ExpiresAt time.Time `json:"expires_at"`
		} `json:"models"`
	}
	if err := c.getJSON(ctx, "/api/ps", &r); err != nil {
		return nil, err
	}
	out := make([]types.RunningModel, 0, len(r.Models))
	for _, m := range r.Models {
		out = append(out, types.RunningModel{
			Name: m.Name, Model: m.Model, Size: m.Size,
			SizeVRAM: m.SizeVRAM, ExpiresAt: m.ExpiresAt,
		})
	}
	return out, nil
}

// Models returns the models available on disk (/api/tags).
func (c *Client) Models(ctx context.Context) ([]types.Model, error) {
	var r struct {
		Models []struct {
			Name       string    `json:"name"`
			Size       int64     `json:"size"`
			ModifiedAt time.Time `json:"modified_at"`
			Details    struct {
				Family            string `json:"family"`
				ParameterSize     string `json:"parameter_size"`
				QuantizationLevel string `json:"quantization_level"`
			} `json:"details"`
		} `json:"models"`
	}
	if err := c.getJSON(ctx, "/api/tags", &r); err != nil {
		return nil, err
	}
	out := make([]types.Model, 0, len(r.Models))
	for _, m := range r.Models {
		out = append(out, types.Model{
			Name: m.Name, Size: m.Size, ModifiedAt: m.ModifiedAt,
			Family: m.Details.Family, Parameter: m.Details.ParameterSize,
			Quant: m.Details.QuantizationLevel,
		})
	}
	return out, nil
}
