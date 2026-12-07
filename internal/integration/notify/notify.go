package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type WebhookEvent struct {
	TunnelID   string `json:"tunnelId"`
	Protocol   string `json:"protocol"`
	PublicIP   string `json:"publicIp"`
	PublicPort int    `json:"publicPort"`
	Timestamp  string `json:"timestamp"`
}

func SendWebhook(ctx context.Context, endpoint string, ev WebhookEvent) error {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return nil
	}

	isTemplate := strings.Contains(endpoint, "#{ip}") || strings.Contains(endpoint, "#{port}") || strings.Contains(endpoint, "#{ipAddr}")
	targetURL := endpoint
	if isTemplate {
		addr := fmt.Sprintf("%s:%d", ev.PublicIP, ev.PublicPort)
		targetURL = strings.ReplaceAll(targetURL, "#{ipAddr}", url.QueryEscape(addr))
		targetURL = strings.ReplaceAll(targetURL, "#{ip}", url.QueryEscape(ev.PublicIP))
		targetURL = strings.ReplaceAll(targetURL, "#{port}", fmt.Sprintf("%d", ev.PublicPort))
	}

	u, err := url.Parse(targetURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("invalid webhook url scheme or host")
	}

	var req *http.Request
	if isTemplate {
		req, err = http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
		if err != nil {
			return err
		}
	} else {
		b, err := json.Marshal(ev)
		if err != nil {
			return err
		}
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(b))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
	}

	cli := &http.Client{
		Timeout: 8 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := cli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("webhook status=%d", resp.StatusCode)
	}
	return nil
}

type TelegramConfig struct {
	BotToken string
	ChatID   string
	ProxyURL string
	BaseURL  string // optional override for testing
}

func SendTelegram(ctx context.Context, cfg TelegramConfig, text string) error {
	if strings.TrimSpace(cfg.BotToken) == "" || strings.TrimSpace(cfg.ChatID) == "" {
		return nil
	}
	base := strings.TrimRight(cfg.BaseURL, "/")
	if base == "" {
		base = "https://api.telegram.org"
	}
	endpoint := fmt.Sprintf("%s/bot%s/sendMessage", base, cfg.BotToken)
	body, _ := json.Marshal(map[string]string{
		"chat_id": cfg.ChatID,
		"text":    text,
	})

	tr := &http.Transport{}
	if p := strings.TrimSpace(cfg.ProxyURL); p != "" {
		if pu, err := url.Parse(p); err == nil {
			tr.Proxy = http.ProxyURL(pu)
		}
	}
	cli := &http.Client{Transport: tr, Timeout: 10 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := cli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("telegram sendMessage status=%d", resp.StatusCode)
	}
	return nil
}
