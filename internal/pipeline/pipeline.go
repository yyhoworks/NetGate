package pipeline

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/yyhoworks/netgate/internal/integration/cloudflare"
	"github.com/yyhoworks/netgate/internal/integration/notify"
	"github.com/yyhoworks/netgate/internal/store"
)

type HookInput struct {
	TunnelID   string `json:"tunnelId"`
	Protocol   string `json:"protocol"`
	PublicIP   string `json:"publicIp"`
	PublicPort int    `json:"publicPort"`
}

type HookResult struct {
	Changed    bool     `json:"changed"`
	TunnelID   string   `json:"tunnelId"`
	PublicAddr string   `json:"publicAddr"`
	Actions    []string `json:"actions"`
}

type Processor struct {
	store    *store.Store
	cf       *cloudflare.Client
	zoneName string
	tgBase   string
	now      func() time.Time
}

func NewProcessor(st *store.Store, cf *cloudflare.Client, zoneName string) *Processor {
	if strings.TrimSpace(zoneName) == "" {
		zoneName = "example.com"
	}
	return &Processor{
		store:    st,
		cf:       cf,
		zoneName: zoneName,
		now:      time.Now,
	}
}

func (p *Processor) HandleTunnelHook(ctx context.Context, in HookInput) (HookResult, error) {
	if in.TunnelID == "" || strings.TrimSpace(in.PublicIP) == "" || in.PublicPort < 1 || in.PublicPort > 65535 {
		return HookResult{}, fmt.Errorf("invalid tunnel hook payload")
	}

	start := time.Now()
	now := p.now()
	tunnel, changed, err := p.store.UpdateTunnelPublicEndpoint(in.TunnelID, in.PublicIP, in.PublicPort)
	if err != nil {
		return HookResult{}, err
	}

	addr := fmt.Sprintf("%s:%d", tunnel.PublicIP, tunnel.PublicPort)
	res := HookResult{
		Changed:    changed,
		TunnelID:   tunnel.ID,
		PublicAddr: addr,
		Actions:    []string{},
	}
	if !changed {
		res.Actions = append(res.Actions, "dedup:unchanged")
		return res, nil
	}

	settings, _ := p.store.GetSettings()

	// 1. Cloudflare A / TXT upsert (if token configured)
	if p.cf != nil && p.cf.Configured() {
		for _, rec := range p.recordsForTunnel(tunnel) {
			if _, err := p.cf.UpsertRecord(ctx, p.zoneName, rec); err != nil {
				res.Actions = append(res.Actions, fmt.Sprintf("cf:%s:error", rec.Type))
			} else {
				res.Actions = append(res.Actions, fmt.Sprintf("cf:%s:%s:ok", rec.Type, rec.Name))
			}
		}
	} else {
		res.Actions = append(res.Actions, "cf:skipped(no-token)")
	}

	// 2. Jump-host Webhook for web tunnel
	if tunnel.ID == "web" && strings.TrimSpace(settings.WebhookURL) != "" && !strings.Contains(settings.WebhookURL, "example.test") {
		err := notify.SendWebhook(ctx, settings.WebhookURL, notify.WebhookEvent{
			TunnelID:   tunnel.ID,
			Protocol:   tunnel.Protocol,
			PublicIP:   tunnel.PublicIP,
			PublicPort: tunnel.PublicPort,
			Timestamp:  now.Format(time.RFC3339),
		})
		if err != nil {
			res.Actions = append(res.Actions, "webhook:error")
		} else {
			res.Actions = append(res.Actions, "webhook:ok")
		}
	} else if tunnel.ID == "web" {
		res.Actions = append(res.Actions, "webhook:skipped")
	}

	// 3. Telegram notification (only when TG env creds present)
	tgToken := os.Getenv("TG_BOT_TOKEN")
	tgChat := os.Getenv("TG_CHAT_ID")
	if tgToken != "" && tgChat != "" {
		msg := fmt.Sprintf("[NetGate] %s 公网端口变更 -> %s (%s)", tunnel.Name, addr, tunnel.Protocol)
		err := notify.SendTelegram(ctx, notify.TelegramConfig{
			BotToken: tgToken,
			ChatID:   tgChat,
			ProxyURL: settings.TelegramProxyURL,
			BaseURL:  p.tgBase,
		}, msg)
		if err != nil {
			res.Actions = append(res.Actions, "tg:error")
		} else {
			res.Actions = append(res.Actions, "tg:ok")
		}
	} else {
		res.Actions = append(res.Actions, "tg:skipped(no-cred)")
	}

	_ = p.store.AppendLog(
		"STUN",
		"warn",
		fmt.Sprintf("%s 公网端口变更 -> %s（%s）", tunnel.Name, addr, strings.Join(res.Actions, ", ")),
		int(time.Since(start).Milliseconds()),
		now,
	)
	return res, nil
}

func (p *Processor) recordsForTunnel(t store.TunnelRule) []cloudflare.Record {
	addr := fmt.Sprintf("%s:%d", t.PublicIP, t.PublicPort)
	switch t.ID {
	case "web":
		return []cloudflare.Record{
			{Type: "A", Name: "*." + p.zoneName, Content: t.PublicIP},
			{Type: "TXT", Name: "*.ipv4." + p.zoneName, Content: addr},
		}
	case "ss":
		return []cloudflare.Record{
			{Type: "TXT", Name: "ss-gohome." + p.zoneName, Content: addr},
		}
	case "wg":
		return []cloudflare.Record{
			{Type: "TXT", Name: "wg-gohome." + p.zoneName, Content: addr},
		}
	default:
		return []cloudflare.Record{
			{Type: "TXT", Name: fmt.Sprintf("%s.%s", t.ID, p.zoneName), Content: addr},
		}
	}
}
