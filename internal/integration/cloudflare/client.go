package cloudflare

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const defaultBaseURL = "https://api.cloudflare.com/client/v4"

type Record struct {
	ID      string `json:"id,omitempty"`
	Type    string `json:"type"`
	Name    string `json:"name"`
	Content string `json:"content"`
	TTL     int    `json:"ttl"`
	Proxied bool   `json:"proxied"`
}

type Client struct {
	mu      sync.RWMutex
	token   string
	baseURL string
	http    *http.Client
}

func NewClient(token string) *Client {
	return &Client{
		token:   strings.TrimSpace(token),
		baseURL: defaultBaseURL,
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *Client) WithBaseURL(u string) *Client {
	c.baseURL = strings.TrimRight(u, "/")
	return c
}

func (c *Client) SetToken(token string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.token = strings.TrimSpace(token)
	c.mu.Unlock()
}

func (c *Client) Configured() bool {
	if c == nil {
		return false
	}
	c.mu.RLock()
	ok := c.token != ""
	c.mu.RUnlock()
	return ok
}

func (c *Client) UpsertRecord(ctx context.Context, zoneName string, rec Record) (bool, error) {
	if !c.Configured() {
		return false, errors.New("cloudflare api token not configured")
	}
	if rec.TTL <= 0 {
		rec.TTL = 120
	}
	zoneID, err := c.findZoneID(ctx, zoneName)
	if err != nil {
		return false, err
	}
	existing, err := c.findRecord(ctx, zoneID, rec.Type, rec.Name)
	if err != nil {
		return false, err
	}
	if existing != nil && existing.Content == rec.Content {
		return false, nil
	}

	method := http.MethodPost
	endpoint := fmt.Sprintf("%s/zones/%s/dns_records", c.baseURL, zoneID)
	if existing != nil {
		method = http.MethodPut
		endpoint = fmt.Sprintf("%s/%s", endpoint, existing.ID)
	}
	if err := c.doJSON(ctx, method, endpoint, rec, nil); err != nil {
		return false, err
	}
	return true, nil
}

func (c *Client) VerifyZone(ctx context.Context, zoneName string) (string, error) {
	if !c.Configured() {
		return "", errors.New("cloudflare api token not configured")
	}
	return c.findZoneID(ctx, zoneName)
}

func (c *Client) CheckRecordMatches(ctx context.Context, zoneName, recType, name, expected string) (bool, error) {
	if !c.Configured() {
		return false, errors.New("cloudflare api token not configured")
	}
	zoneID, err := c.findZoneID(ctx, zoneName)
	if err != nil {
		return false, err
	}
	existing, err := c.findRecord(ctx, zoneID, recType, name)
	if err != nil {
		return false, err
	}
	return existing != nil && existing.Content == expected, nil
}

func (c *Client) findZoneID(ctx context.Context, zoneName string) (string, error) {
	u := fmt.Sprintf("%s/zones?name=%s", c.baseURL, url.QueryEscape(zoneName))
	var out struct {
		Result []struct {
			ID string `json:"id"`
		} `json:"result"`
	}
	if err := c.doJSON(ctx, http.MethodGet, u, nil, &out); err != nil {
		return "", err
	}
	if len(out.Result) == 0 {
		return "", fmt.Errorf("cloudflare zone %q not found", zoneName)
	}
	return out.Result[0].ID, nil
}

func (c *Client) findRecord(ctx context.Context, zoneID, recType, name string) (*Record, error) {
	u := fmt.Sprintf("%s/zones/%s/dns_records?type=%s&name=%s",
		c.baseURL, zoneID, url.QueryEscape(recType), url.QueryEscape(name))
	var out struct {
		Result []Record `json:"result"`
	}
	if err := c.doJSON(ctx, http.MethodGet, u, nil, &out); err != nil {
		return nil, err
	}
	if len(out.Result) == 0 {
		return nil, nil
	}
	return &out.Result[0], nil
}

func (c *Client) doJSON(ctx context.Context, method, endpoint string, body any, dst any) error {
	var rdr *bytes.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = bytes.NewReader(b)
	} else {
		rdr = bytes.NewReader(nil)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, rdr)
	if err != nil {
		return err
	}
	c.mu.RLock()
	tok := c.token
	c.mu.RUnlock()
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("cloudflare api %s %s status=%d", method, endpoint, resp.StatusCode)
	}
	if dst != nil {
		return json.NewDecoder(resp.Body).Decode(dst)
	}
	return nil
}
