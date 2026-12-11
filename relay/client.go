// Package relay provides a zero-dependency, read-only Go client for checking
// daily LLM API relay survival snapshots published by https://jvlangai.com/alive
// and auditing base URL normalization for n8n, Dify, Open WebUI, and LobeChat.
package relay

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// DefaultAliveURL is the public read-only aggregated survival snapshot endpoint.
const DefaultAliveURL = "https://jvlangai.com/assets/v2/data/alive.json"

// Station represents an aggregated public relay status entry.
type Station struct {
	Name   string   `json:"n"`
	Host   string   `json:"h"`
	Detail string   `json:"d"`
	Quotes int      `json:"q"`
	Time   string   `json:"t"`
	OK     int      `json:"ok"`
	Fail   int      `json:"fail"`
	Models []string `json:"mk"`
	GoPath string   `json:"o"`
}

// Snapshot is the daily survival snapshot returned by DefaultAliveURL.
type Snapshot struct {
	Day     string    `json:"day"`
	Stable  []Station `json:"s"`
	Recent  []Station `json:"r"`
	Warning []Station `json:"w"`
}

// Summary holds high-level survival statistics.
type Summary struct {
	Day          string  `json:"day"`
	Total        int     `json:"total"`
	Online       int     `json:"online"`
	RecentDown   int     `json:"recentDown"`
	WarningDown  int     `json:"warningDown"`
	SurvivalRate float64 `json:"survivalRate"`
	VerifyURL    string  `json:"verifyUrl"`
}

// Client fetches public read-only survival snapshots without transmitting user keys.
type Client struct {
	HTTPClient *http.Client
	AliveURL   string
}

// NewClient constructs a read-only Client with sensible defaults.
func NewClient() *Client {
	return &Client{
		HTTPClient: &http.Client{Timeout: 10 * time.Second},
		AliveURL:   DefaultAliveURL,
	}
}

// FetchSnapshot retrieves the latest daily survival snapshot.
func (c *Client) FetchSnapshot(ctx context.Context) (*Snapshot, error) {
	url := c.AliveURL
	if url == "" {
		url = DefaultAliveURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "jvlang-relay-go/0.1.0 (+https://jvlangai.com/alive)")
	hc := c.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected HTTP status %d from %s", resp.StatusCode, url)
	}
	var snap Snapshot
	if err := json.NewDecoder(resp.Body).Decode(&snap); err != nil {
		return nil, err
	}
	return &snap, nil
}

// Summarize computes aggregate counts and survival rate from a Snapshot.
func Summarize(s *Snapshot) Summary {
	total := len(s.Stable) + len(s.Recent) + len(s.Warning)
	rate := 0.0
	if total > 0 {
		rate = float64(len(s.Stable)) * 100.0 / float64(total)
	}
	return Summary{
		Day:          s.Day,
		Total:        total,
		Online:       len(s.Stable),
		RecentDown:   len(s.Recent),
		WarningDown:  len(s.Warning),
		SurvivalRate: rate,
		VerifyURL:    "https://jvlangai.com/alive?utm_source=pkg_go_dev",
	}
}

// NormalizeBaseURL fixes common double-/v1 path mistakes for n8n, Dify, Open WebUI, and LobeChat.
func NormalizeBaseURL(platform, rawURL string) (string, string) {
	u := strings.TrimSpace(rawURL)
	u = strings.TrimRight(u, "/")
	for strings.HasSuffix(u, "/v1/v1") {
		u = strings.TrimSuffix(u, "/v1")
	}
	base := strings.TrimSuffix(u, "/v1")
	switch strings.ToLower(strings.TrimSpace(platform)) {
	case "dify", "openwebui", "open-webui", "lobechat":
		return base + "/v1", "OpenAI-compatible base URL requires a single /v1 suffix."
	case "n8n-claude", "anthropic":
		return base + "/v1/messages", "Use n8n HTTP Request node targeting /v1/messages to avoid hardcoded official host 400 errors."
	case "n8n-openai":
		return base + "/v1/chat/completions", "Target /v1/chat/completions directly in n8n HTTP Request node."
	default:
		return base + "/v1", "Normalized to single /v1 suffix."
	}
}
