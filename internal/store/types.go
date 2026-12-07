package store

import (
	"strings"
	"time"
)

type ProxyRule struct {
	ID                    string   `json:"id"`
	Name                  string   `json:"name"`
	Host                  string   `json:"host"`
	ExtraHosts            []string `json:"extraHosts,omitempty"`
	Target                string   `json:"target"`
	Mode                  string   `json:"mode"` // always | admin | other
	Enabled               bool     `json:"enabled"`
	TempUntil             int64    `json:"-"`
	TempRemainingSec      int      `json:"tempRemainingSec"`
	Preset                string   `json:"preset"`
	Websocket             bool     `json:"websocket"`
	TLSInsecureSkipVerify bool     `json:"tlsInsecureSkipVerify"`
	LanOnly               bool     `json:"lanOnly"`
}

func (p ProxyRule) IsActiveAt(now time.Time) bool {
	if p.Enabled {
		return true
	}
	return p.TempUntil > now.Unix()
}

// AllHosts returns the primary host followed by unique trimmed extra hosts.
func (p ProxyRule) AllHosts() []string {
	seen := map[string]bool{}
	var out []string
	add := func(h string) {
		h = strings.TrimSpace(strings.ToLower(h))
		if h == "" || seen[h] {
			return
		}
		seen[h] = true
		out = append(out, h)
	}
	add(p.Host)
	for _, h := range p.ExtraHosts {
		add(h)
	}
	return out
}

type ProxyRuleInput struct {
	Name                  string   `json:"name"`
	Host                  string   `json:"host"`
	ExtraHosts            []string `json:"extraHosts,omitempty"`
	Target                string   `json:"target"`
	Mode                  string   `json:"mode"`
	Preset                string   `json:"preset"`
	Enabled               *bool    `json:"enabled,omitempty"`
	Websocket             bool     `json:"websocket"`
	TLSInsecureSkipVerify bool     `json:"tlsInsecureSkipVerify"`
	LanOnly               bool     `json:"lanOnly"`
}

type ProxyRulePatch struct {
	Name                  *string   `json:"name,omitempty"`
	Host                  *string   `json:"host,omitempty"`
	ExtraHosts            *[]string `json:"extraHosts,omitempty"`
	Target                *string   `json:"target,omitempty"`
	Mode                  *string   `json:"mode,omitempty"`
	Enabled               *bool     `json:"enabled,omitempty"`
	Preset                *string   `json:"preset,omitempty"`
	Websocket             *bool     `json:"websocket,omitempty"`
	TLSInsecureSkipVerify *bool     `json:"tlsInsecureSkipVerify,omitempty"`
	LanOnly               *bool     `json:"lanOnly,omitempty"`
}

type TunnelRule struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Protocol        string   `json:"protocol"` // TCP | UDP
	LanPort         int      `json:"lanPort"`
	PublicIP        string   `json:"publicIp"`
	PublicPort      int      `json:"publicPort"`
	ForwardTarget   string   `json:"forwardTarget"`
	Enabled         bool     `json:"enabled"`
	SyncTargets     []string `json:"syncTargets"`
	StunServer      string   `json:"stunServer"`
	DnsARecords     []string `json:"dnsARecords"`
	DnsTxtRecords   []string `json:"dnsTxtRecords"`
	WebhookEnabled  bool     `json:"webhookEnabled"`
	TelegramEnabled bool     `json:"telegramEnabled"`
	NotifyTemplate  string   `json:"notifyTemplate,omitempty"`
}

type TunnelRuleInput struct {
	ID              string   `json:"id,omitempty"`
	Name            string   `json:"name"`
	Protocol        string   `json:"protocol"`
	LanPort         int      `json:"lanPort"`
	ForwardTarget   string   `json:"forwardTarget"`
	Enabled         *bool    `json:"enabled,omitempty"`
	SyncTargets     []string `json:"syncTargets,omitempty"`
	StunServer      string   `json:"stunServer,omitempty"`
	DnsARecords     []string `json:"dnsARecords,omitempty"`
	DnsTxtRecords   []string `json:"dnsTxtRecords,omitempty"`
	WebhookEnabled  *bool    `json:"webhookEnabled,omitempty"`
	TelegramEnabled *bool    `json:"telegramEnabled,omitempty"`
	NotifyTemplate  string   `json:"notifyTemplate,omitempty"`
}

type TunnelRulePatch struct {
	Name            *string   `json:"name,omitempty"`
	Protocol        *string   `json:"protocol,omitempty"`
	LanPort         *int      `json:"lanPort,omitempty"`
	ForwardTarget   *string   `json:"forwardTarget,omitempty"`
	Enabled         *bool     `json:"enabled,omitempty"`
	SyncTargets     *[]string `json:"syncTargets,omitempty"`
	StunServer      *string   `json:"stunServer,omitempty"`
	DnsARecords     *[]string `json:"dnsARecords,omitempty"`
	DnsTxtRecords   *[]string `json:"dnsTxtRecords,omitempty"`
	WebhookEnabled  *bool     `json:"webhookEnabled,omitempty"`
	TelegramEnabled *bool     `json:"telegramEnabled,omitempty"`
	NotifyTemplate  *string   `json:"notifyTemplate,omitempty"`
}

type DdnsRecord struct {
	RecordType string `json:"recordType"` // AAAA | A | TXT
	Host       string `json:"host"`
	Value      string `json:"value"`
	Source     string `json:"source"` // ddns-go | natter
	InSync     bool   `json:"inSync"`
}

type CertStatus struct {
	PrimaryDomain string `json:"primaryDomain"`
	SanCount      int    `json:"sanCount"`
	DaysRemaining int    `json:"daysRemaining"`
	ExpiresAt     string `json:"expiresAt"`
	Issuer        string `json:"issuer"`
	Source        string `json:"source"` // x509 | demo
}

type EngineStatus struct {
	Name          string `json:"name"`
	Version       string `json:"version"`
	LatestVersion string `json:"latestVersion,omitempty"`
	BinaryPath    string `json:"binaryPath,omitempty"`
	Running       bool   `json:"running"`
	MemoryMB      int    `json:"memoryMb"`
}

type ActivityLog struct {
	Timestamp  string `json:"timestamp"`
	Category   string `json:"category"`
	Level      string `json:"level"` // ok | info | warn | bad
	Message    string `json:"message"`
	DurationMs int    `json:"durationMs"`
}

type Settings struct {
	ZoneName                  string   `json:"zoneName"`
	NetInterface              string   `json:"netInterface"`
	AcmeEmail                 string   `json:"acmeEmail"`
	CertDomains               []string `json:"certDomains"`
	ListenPorts               []int    `json:"listenPorts"`
	IkuaiEndpoint             string   `json:"ikuaiEndpoint"`
	WebhookURL                string   `json:"webhookUrl"`
	TelegramProxyURL          string   `json:"telegramProxyUrl"`
	TelegramChatID            string   `json:"telegramChatId,omitempty"`
	DdnsIntervalSec           int      `json:"ddnsIntervalSec"`
	DdnsTtl                   int      `json:"ddnsTtl"`
	DdnsIpv6Enabled           bool     `json:"ddnsIpv6Enabled"`
	DdnsIpv6GetType           string   `json:"ddnsIpv6GetType"`
	DdnsIpv6Url               string   `json:"ddnsIpv6Url"`
	DdnsIpv6Reg               string   `json:"ddnsIpv6Reg"`
	DdnsIpv6Domains           []string `json:"ddnsIpv6Domains"`
	DdnsIpv4Enabled           bool     `json:"ddnsIpv4Enabled"`
	DdnsIpv4GetType           string   `json:"ddnsIpv4GetType"`
	DdnsIpv4Url               string   `json:"ddnsIpv4Url"`
	DdnsIpv4Domains           []string `json:"ddnsIpv4Domains"`
	CloudflareTokenConfigured bool     `json:"cloudflareTokenConfigured"`
	TelegramConfigured        bool     `json:"telegramConfigured"`
	CloudflareToken           string   `json:"cloudflareToken,omitempty"`
	TelegramBotToken          string   `json:"telegramBotToken,omitempty"`
}
