package flomorphic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const maxResponseBytes = 8 << 20

// Client is a minimal FloMorphic API client for POST /process.
type Client struct {
	baseURL   string
	jwtSecret string
	http      *http.Client
}

// New returns nil when FloMorphic is not configured.
func New(baseURL, jwtSecret string, timeoutSec int) *Client {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil
	}
	if timeoutSec <= 0 {
		timeoutSec = 20
	}
	return &Client{
		baseURL:   baseURL,
		jwtSecret: strings.TrimSpace(jwtSecret),
		http:      &http.Client{Timeout: time.Duration(timeoutSec) * time.Second},
	}
}

// Configured reports whether a base URL is set.
func (c *Client) Configured() bool { return c != nil && c.baseURL != "" }

// StartProcessBody mirrors FloMorphic POST /process.
type StartProcessBody struct {
	FlowID    string         `json:"flowId"`
	ContextID string         `json:"contextId"`
	Entry     map[string]any `json:"entry,omitempty"`
	Meta      map[string]any `json:"meta,omitempty"`
}

// StartProcess launches a workflow run and returns FloMorphic's data payload.
func (c *Client) StartProcess(ctx context.Context, body StartProcessBody) (json.RawMessage, error) {
	if !c.Configured() {
		return nil, fmt.Errorf("flomorphic is not configured")
	}
	return c.do(ctx, http.MethodPost, "/process", body)
}

func (c *Client) do(ctx context.Context, method, path string, body any) (json.RawMessage, error) {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rdr = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, rdr)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	if c.jwtSecret != "" {
		tok, err := c.token()
		if err != nil {
			return nil, fmt.Errorf("sign FloMorphic token: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+tok)
	}

	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes))
	if err != nil {
		return nil, err
	}

	var envelope struct {
		Data  json.RawMessage `json:"data"`
		Error any             `json:"error"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		if res.StatusCode >= 300 {
			return nil, fmt.Errorf("flomorphic %s %s: %s: %s", method, path, res.Status, truncate(string(raw), 200))
		}
		return raw, nil
	}
	if res.StatusCode >= 300 || envelope.Error != nil {
		return nil, fmt.Errorf("flomorphic %s %s: %s: %v", method, path, res.Status, envelope.Error)
	}
	if len(envelope.Data) == 0 {
		return raw, nil
	}
	return envelope.Data, nil
}

func (c *Client) token() (string, error) {
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"admin": true})
	return tok.SignedString([]byte(c.jwtSecret))
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
