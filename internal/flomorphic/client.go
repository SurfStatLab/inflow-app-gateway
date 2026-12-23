package flomorphic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const maxResponseBytes = 8 << 20

// Client is a FloMorphic API client for trigger CRUD and webhook proxying.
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

// BaseURL is the FloMorphic API origin.
func (c *Client) BaseURL() string {
	if c == nil {
		return ""
	}
	return c.baseURL
}

// WebhookAuth mirrors FloMorphic models.WebhookAuth.
type WebhookAuth struct {
	Method        string `json:"method"`
	HeaderKey     string `json:"headerKey,omitempty"`
	HeaderPattern string `json:"headerPattern,omitempty"`
	HashAlgo      string `json:"hashAlgo,omitempty"`
	Digest        string `json:"digest,omitempty"`
	Secret        string `json:"secret,omitempty"`
}

// Trigger is the subset of a FloMorphic trigger the gateway needs.
type Trigger struct {
	ID          string       `json:"id"`
	Kind        string       `json:"kind"`
	FlowID      string       `json:"flowId"`
	StartNodeID string       `json:"startNodeId,omitempty"`
	Title       string       `json:"title"`
	Enabled     bool         `json:"enabled"`
	ContextMode string       `json:"contextMode,omitempty"`
	ContextID   string       `json:"contextId,omitempty"`
	Slug        string       `json:"slug,omitempty"`
	Methods     []string     `json:"methods,omitempty"`
	Auth        *WebhookAuth `json:"auth,omitempty"`
	WhitelistIP []string     `json:"whitelistIp,omitempty"`
	URL         string       `json:"url,omitempty"`
	HasSecret   bool         `json:"hasSecret,omitempty"`
}

type page[T any] struct {
	List []T `json:"list"`
}

// ListTriggers returns triggers bound to a flow.
func (c *Client) ListTriggers(ctx context.Context, flowID string) ([]Trigger, error) {
	q := url.Values{}
	q.Set("flowId", flowID)
	q.Set("per_page", "20")
	raw, err := c.do(ctx, http.MethodGet, "/trigger?"+q.Encode(), nil, true)
	if err != nil {
		return nil, err
	}
	var p page[Trigger]
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("decode trigger list: %w", err)
	}
	return p.List, nil
}

// UpsertTrigger creates or updates a FloMorphic trigger.
func (c *Client) UpsertTrigger(ctx context.Context, t Trigger) (*Trigger, error) {
	raw, err := c.do(ctx, http.MethodPost, "/trigger", t, true)
	if err != nil {
		return nil, err
	}
	var out Trigger
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("decode trigger: %w", err)
	}
	return &out, nil
}

// ProxyHook forwards a public app call to FloMorphic /hooks/:slug.
func (c *Client) ProxyHook(ctx context.Context, slug, method, rawQuery string, header http.Header, body []byte) (int, http.Header, []byte, error) {
	if !c.Configured() {
		return 0, nil, nil, fmt.Errorf("flomorphic is not configured")
	}
	u := c.baseURL + "/hooks/" + url.PathEscape(slug)
	if rawQuery != "" {
		u += "?" + rawQuery
	}
	var rdr io.Reader
	if len(body) > 0 {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rdr)
	if err != nil {
		return 0, nil, nil, err
	}
	for _, key := range []string{"Content-Type", "Accept", "Authorization", "X-Signature"} {
		if v := header.Get(key); v != "" {
			req.Header.Set(key, v)
		}
	}
	for k, vals := range header {
		lk := strings.ToLower(k)
		if lk == "content-type" || lk == "accept" || lk == "authorization" || lk == "x-signature" || lk == "host" || lk == "content-length" {
			continue
		}
		if strings.HasPrefix(lk, "x-") {
			for _, v := range vals {
				req.Header.Add(k, v)
			}
		}
	}
	res, err := c.http.Do(req)
	if err != nil {
		return 0, nil, nil, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes))
	if err != nil {
		return 0, nil, nil, err
	}
	return res.StatusCode, res.Header.Clone(), raw, nil
}

func (c *Client) do(ctx context.Context, method, path string, body any, auth bool) (json.RawMessage, error) {
	if !c.Configured() {
		return nil, fmt.Errorf("flomorphic is not configured")
	}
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
	if auth && c.jwtSecret != "" {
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
