package store

import "time"

type ProxyRule struct {
	ID                    string `json:"id"`
	Name                  string `json:"name"`
	Host                  string `json:"host"`
	Target                string `json:"target"`
	Mode                  string `json:"mode"` // always | admin | other
	Enabled               bool   `json:"enabled"`
	TempUntil             int64  `json:"-"`
	TempRemainingSec      int    `json:"tempRemainingSec"`
	Preset                string `json:"preset"`
	Websocket             bool   `json:"websocket"`
	TLSInsecureSkipVerify bool   `json:"tlsInsecureSkipVerify"`
}

func (p ProxyRule) IsActiveAt(now time.Time) bool {
	if p.Enabled {
		return true
	}
	return p.TempUntil > now.Unix()
}

type ProxyRuleInput struct {
	Name                  string `json:"name"`
	Host                  string `json:"host"`
	Target                string `json:"target"`
	Mode                  string `json:"mode"`
	Preset                string `json:"preset"`
	Enabled               *bool  `json:"enabled,omitempty"`
	Websocket             bool   `json:"websocket"`
	TLSInsecureSkipVerify bool   `json:"tlsInsecureSkipVerify"`
}

type ProxyRulePatch struct {
	Name                  *string `json:"name,omitempty"`
	Host                  *string `json:"host,omitempty"`
	Target                *string `json:"target,omitempty"`
	Mode                  *string `json:"mode,omitempty"`
	Enabled               *bool   `json:"enabled,omitempty"`
	Preset                *string `json:"preset,omitempty"`
	Websocket             *bool   `json:"websocket,omitempty"`
	TLSInsecureSkipVerify *bool   `json:"tlsInsecureSkipVerify,omitempty"`
}

type TunnelRule struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Protocol      string   `json:"protocol"` // TCP | UDP
	LanPort       int      `json:"lanPort"`
	PublicIP      string   `json:"publicIp"`
	PublicPort    int      `json:"publicPort"`
	ForwardTarget string   `json:"forwardTarget"`
	Enabled       bool     `json:"enabled"`
	SyncTargets   []string `json:"syncTargets"`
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
	ZoneName                  string `json:"zoneName"`
	NetInterface              string `json:"netInterface"`
	IkuaiEndpoint             string `json:"ikuaiEndpoint"`
	WebhookURL                string `json:"webhookUrl"`
	TelegramProxyURL          string `json:"telegramProxyUrl"`
	TelegramChatID            string `json:"telegramChatId,omitempty"`
	DdnsIntervalSec           int    `json:"ddnsIntervalSec"`
	CloudflareTokenConfigured bool   `json:"cloudflareTokenConfigured"`
	TelegramConfigured        bool   `json:"telegramConfigured"`
	CloudflareToken           string `json:"cloudflareToken,omitempty"`
	TelegramBotToken          string `json:"telegramBotToken,omitempty"`
}

type TunnelRuleInput struct {
	Name          string   `json:"name"`
	Protocol      string   `json:"protocol"`
	LanPort       int      `json:"lanPort"`
	ForwardTarget string   `json:"forwardTarget"`
	Enabled       *bool    `json:"enabled,omitempty"`
	SyncTargets   []string `json:"syncTargets,omitempty"`
}
