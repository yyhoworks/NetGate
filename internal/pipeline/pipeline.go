package pipeline

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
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
	mu       sync.Mutex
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

func (p *Processor) SetZone(zoneName string) {
	if p == nil || strings.TrimSpace(zoneName) == "" {
		return
	}
	p.mu.Lock()
	p.zoneName = strings.TrimSpace(zoneName)
	p.mu.Unlock()
}

func (p *Processor) HandleTunnelHook(ctx context.Context, in HookInput) (HookResult, error) {
	if in.TunnelID == "" || strings.TrimSpace(in.PublicIP) == "" || in.PublicPort < 1 || in.PublicPort > 65535 {
		return HookResult{}, fmt.Errorf("invalid tunnel hook payload")
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	start := time.Now()
	now := p.now()
	cur, err := p.store.GetTunnel(in.TunnelID)
	if err != nil {
		return HookResult{}, err
	}
	ip := strings.TrimSpace(in.PublicIP)
	addr := fmt.Sprintf("%s:%d", ip, in.PublicPort)

	if cur.PublicIP == ip && cur.PublicPort == in.PublicPort {
		return HookResult{
			Changed:    false,
			TunnelID:   cur.ID,
			PublicAddr: addr,
			Actions:    []string{"dedup:unchanged"},
		}, nil
	}

	targetTunnel := cur
	targetTunnel.PublicIP = ip
	targetTunnel.PublicPort = in.PublicPort

	settings, _ := p.store.GetSettings()
	actions := []string{}
	cfFailed := false

	// 1. Cloudflare A / TXT upsert BEFORE persisting dedup marker so failures are retried cleanly
	records := p.recordsForTunnel(targetTunnel)
	if p.cf != nil && p.cf.Configured() && len(records) > 0 {
		for _, rec := range records {
			if _, err := p.cf.UpsertRecord(ctx, p.zoneName, rec); err != nil {
				cfFailed = true
				actions = append(actions, fmt.Sprintf("cf:%s:error", rec.Type))
			} else {
				actions = append(actions, fmt.Sprintf("cf:%s:%s:ok", rec.Type, rec.Name))
			}
		}
	} else {
		actions = append(actions, "cf:skipped(no-token)")
	}

	if cfFailed {
		_ = p.store.AppendLog(
			"STUN",
			"bad",
			fmt.Sprintf("%s 公网端口 %s 同步 Cloudflare 失败，待下次回调重试（%s）", cur.Name, addr, strings.Join(actions, ", ")),
			int(time.Since(start).Milliseconds()),
			now,
		)
		return HookResult{Changed: true, TunnelID: cur.ID, PublicAddr: addr, Actions: actions}, fmt.Errorf("cloudflare sync failed; endpoint not committed so next hook will retry")
	}

	// 2. Persist observed endpoint only after primary DNS sync succeeds
	if _, _, err := p.store.UpdateTunnelPublicEndpoint(cur.ID, ip, in.PublicPort); err != nil {
		return HookResult{}, err
	}

	// 3. Jump-host Webhook when enabled on tunnel (or legacy web tunnel)
	wantWebhook := cur.WebhookEnabled || (cur.ID == "web" && len(cur.DnsARecords) == 0 && len(cur.DnsTxtRecords) == 0)
	if wantWebhook && strings.TrimSpace(settings.WebhookURL) != "" && !strings.Contains(settings.WebhookURL, "example.test") {
		err := notify.SendWebhook(ctx, settings.WebhookURL, notify.WebhookEvent{
			TunnelID:   cur.ID,
			Protocol:   cur.Protocol,
			PublicIP:   ip,
			PublicPort: in.PublicPort,
			Timestamp:  now.Format(time.RFC3339),
		})
		if err != nil {
			actions = append(actions, "webhook:error")
		} else {
			actions = append(actions, "webhook:ok")
		}
	} else if wantWebhook {
		actions = append(actions, "webhook:skipped")
	}

	// 4. Telegram notification when enabled on tunnel and credentials exist
	tgToken := os.Getenv("TG_BOT_TOKEN")
	tgChat := strings.TrimSpace(settings.TelegramChatID)
	if tgChat == "" {
		tgChat = os.Getenv("TG_CHAT_ID")
	}
	if cur.TelegramEnabled && tgToken != "" && tgChat != "" {
		msg := buildNotifyMessage(cur, ip, in.PublicPort)
		err := notify.SendTelegram(ctx, notify.TelegramConfig{
			BotToken: tgToken,
			ChatID:   tgChat,
			ProxyURL: settings.TelegramProxyURL,
			BaseURL:  p.tgBase,
		}, msg)
		if err != nil {
			actions = append(actions, "tg:error")
		} else {
			actions = append(actions, "tg:ok")
		}
	} else {
		actions = append(actions, "tg:skipped(no-cred)")
	}

	_ = p.store.AppendLog(
		"STUN",
		"warn",
		fmt.Sprintf("%s 公网端口变更 -> %s（%s）", cur.Name, addr, strings.Join(actions, ", ")),
		int(time.Since(start).Milliseconds()),
		now,
	)
	return HookResult{Changed: true, TunnelID: cur.ID, PublicAddr: addr, Actions: actions}, nil
}

func buildNotifyMessage(t store.TunnelRule, ip string, port int) string {
	addr := fmt.Sprintf("%s:%d", ip, port)
	if tpl := strings.TrimSpace(t.NotifyTemplate); tpl != "" {
		tpl = strings.ReplaceAll(tpl, "#{ipAddr}", addr)
		tpl = strings.ReplaceAll(tpl, "#{ip}", ip)
		tpl = strings.ReplaceAll(tpl, "#{port}", fmt.Sprintf("%d", port))
		return tpl
	}
	return fmt.Sprintf("[NetGate] %s 公网端口变更 -> %s (%s)", t.Name, addr, t.Protocol)
}

func (p *Processor) recordsForTunnel(t store.TunnelRule) []cloudflare.Record {
	addr := fmt.Sprintf("%s:%d", t.PublicIP, t.PublicPort)
	if len(t.DnsARecords) > 0 || len(t.DnsTxtRecords) > 0 {
		out := make([]cloudflare.Record, 0, len(t.DnsARecords)+len(t.DnsTxtRecords))
		for _, host := range t.DnsARecords {
			out = append(out, cloudflare.Record{Type: "A", Name: host, Content: t.PublicIP})
		}
		for _, host := range t.DnsTxtRecords {
			out = append(out, cloudflare.Record{Type: "TXT", Name: host, Content: addr})
		}
		return out
	}
	switch t.ID {
	case "web":
		return []cloudflare.Record{
			{Type: "A", Name: "*." + p.zoneName, Content: t.PublicIP},
			{Type: "A", Name: "*.ipv4." + p.zoneName, Content: t.PublicIP},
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
