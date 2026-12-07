package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var (
	validZoneRe    = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)
	validWildDomRe = regexp.MustCompile(`^(\*\.)?[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)
	validIfaceRe   = regexp.MustCompile(`^[a-zA-Z0-9._:-]+$`)
	validEmailRe   = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
)

func defaultSettings() Settings {
	return Settings{
		ZoneName:                  "example.com",
		NetInterface:              "eth0",
		AcmeEmail:                 "",
		CertDomains:               []string{"*.example.com", "*.ipv6.example.com", "*.ipv4.example.com"},
		ListenPorts:               []int{443, 6888},
		IkuaiEndpoint:             "http://192.168.1.1",
		WebhookURL:                "https://hook.example.test/port-sync",
		TelegramProxyURL:          "http://192.168.1.3:7890",
		TelegramChatID:            os.Getenv("TG_CHAT_ID"),
		DdnsIntervalSec:           300,
		DdnsTtl:                   120,
		DdnsIpv6Enabled:           true,
		DdnsIpv6GetType:           "netInterface",
		DdnsIpv6Url:               "https://6.ipw.cn",
		DdnsIpv6Reg:               "@1",
		DdnsIpv6Domains:           []string{"*.example.com", "*.ipv6.example.com"},
		DdnsIpv4Enabled:           false,
		DdnsIpv4GetType:           "url",
		DdnsIpv4Url:               "https://4.ipw.cn",
		DdnsIpv4Domains:           []string{},
		CloudflareTokenConfigured: os.Getenv("CF_API_TOKEN") != "",
		TelegramConfigured:        os.Getenv("TG_BOT_TOKEN") != "",
	}
}

func (s *Store) GetSettings() (Settings, error) {
	cfg := defaultSettings()
	rows, err := s.db.Query(`SELECT key, value FROM settings`)
	if err != nil {
		return cfg, err
	}
	defer rows.Close()

	hasCertDomains := false
	hasIpv6Domains := false
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return cfg, err
		}
		switch k {
		case "zone_name":
			if strings.TrimSpace(v) != "" {
				cfg.ZoneName = v
			}
		case "net_interface":
			if strings.TrimSpace(v) != "" {
				cfg.NetInterface = v
			}
		case "acme_email":
			cfg.AcmeEmail = v
		case "cert_domains_json":
			var list []string
			if json.Unmarshal([]byte(v), &list) == nil && len(list) > 0 {
				cfg.CertDomains = list
				hasCertDomains = true
			}
		case "listen_ports_json":
			var ports []int
			if json.Unmarshal([]byte(v), &ports) == nil && len(ports) > 0 {
				cfg.ListenPorts = ports
			}
		case "ikuai_endpoint":
			cfg.IkuaiEndpoint = v
		case "webhook_url":
			cfg.WebhookURL = v
		case "telegram_proxy_url":
			cfg.TelegramProxyURL = v
		case "telegram_chat_id":
			cfg.TelegramChatID = v
		case "ddns_interval_sec":
			var sec int
			if _, err := fmt.Sscanf(v, "%d", &sec); err == nil && sec >= 60 {
				cfg.DdnsIntervalSec = sec
			}
		case "ddns_ttl":
			var ttl int
			if _, err := fmt.Sscanf(v, "%d", &ttl); err == nil && ttl >= 60 {
				cfg.DdnsTtl = ttl
			}
		case "ddns_ipv6_enabled":
			cfg.DdnsIpv6Enabled = v == "true" || v == "1"
		case "ddns_ipv6_get_type":
			if v == "netInterface" || v == "url" {
				cfg.DdnsIpv6GetType = v
			}
		case "ddns_ipv6_url":
			if strings.TrimSpace(v) != "" {
				cfg.DdnsIpv6Url = v
			}
		case "ddns_ipv6_reg":
			cfg.DdnsIpv6Reg = v
		case "ddns_ipv6_domains_json":
			var list []string
			if json.Unmarshal([]byte(v), &list) == nil {
				cfg.DdnsIpv6Domains = list
				hasIpv6Domains = true
			}
		case "ddns_ipv4_enabled":
			cfg.DdnsIpv4Enabled = v == "true" || v == "1"
		case "ddns_ipv4_get_type":
			if v == "netInterface" || v == "url" {
				cfg.DdnsIpv4GetType = v
			}
		case "ddns_ipv4_url":
			if strings.TrimSpace(v) != "" {
				cfg.DdnsIpv4Url = v
			}
		case "ddns_ipv4_domains_json":
			var list []string
			if json.Unmarshal([]byte(v), &list) == nil {
				cfg.DdnsIpv4Domains = list
			}
		}
	}
	if !hasCertDomains {
		cfg.CertDomains = []string{"*." + cfg.ZoneName, "*.ipv6." + cfg.ZoneName, "*.ipv4." + cfg.ZoneName}
	}
	if !hasIpv6Domains {
		cfg.DdnsIpv6Domains = []string{"*." + cfg.ZoneName, "*.ipv6." + cfg.ZoneName}
	}
	return cfg, rows.Err()
}

func (s *Store) SaveSettings(cfg Settings) (Settings, error) {
	prev, _ := s.GetSettings()
	if cfg.DdnsIntervalSec < 60 || cfg.DdnsIntervalSec > 3600 {
		return Settings{}, errors.New("ddnsIntervalSec must be between 60 and 3600")
	}
	if cfg.DdnsTtl == 0 {
		cfg.DdnsTtl = prev.DdnsTtl
	}
	if cfg.DdnsTtl < 60 || cfg.DdnsTtl > 86400 {
		return Settings{}, errors.New("ddnsTtl must be between 60 and 86400")
	}
	zone := strings.TrimSpace(strings.ToLower(cfg.ZoneName))
	if zone == "" {
		zone = "example.com"
	}
	if !validZoneRe.MatchString(zone) {
		return Settings{}, errors.New("invalid zoneName: must be a valid domain like example.com")
	}
	iface := strings.TrimSpace(cfg.NetInterface)
	if iface == "" {
		iface = "eth0"
	}
	if !validIfaceRe.MatchString(iface) {
		return Settings{}, errors.New("invalid netInterface name")
	}
	email := strings.TrimSpace(cfg.AcmeEmail)
	if email != "" && !validEmailRe.MatchString(email) {
		return Settings{}, errors.New("invalid acmeEmail format")
	}

	certDomains := cleanStringList(cfg.CertDomains, true)
	if len(certDomains) == 0 {
		certDomains = []string{"*." + zone, "*.ipv6." + zone, "*.ipv4." + zone}
	}
	for _, d := range certDomains {
		if !validWildDomRe.MatchString(d) {
			return Settings{}, fmt.Errorf("invalid cert domain %q", d)
		}
	}

	ports := cfg.ListenPorts
	if len(ports) == 0 {
		ports = prev.ListenPorts
		if len(ports) == 0 {
			ports = []int{443, 6888}
		}
	}
	for _, p := range ports {
		if p < 1 || p > 65535 {
			return Settings{}, fmt.Errorf("invalid listen port %d", p)
		}
	}

	v6Domains := cleanStringList(cfg.DdnsIpv6Domains, true)
	for _, d := range v6Domains {
		if !validWildDomRe.MatchString(d) {
			return Settings{}, fmt.Errorf("invalid IPv6 DDNS domain %q", d)
		}
	}
	v4Domains := cleanStringList(cfg.DdnsIpv4Domains, true)
	for _, d := range v4Domains {
		if !validWildDomRe.MatchString(d) {
			return Settings{}, fmt.Errorf("invalid IPv4 DDNS domain %q", d)
		}
	}
	v6Type := cfg.DdnsIpv6GetType
	if v6Type != "netInterface" && v6Type != "url" {
		v6Type = "netInterface"
	}
	v4Type := cfg.DdnsIpv4GetType
	if v4Type != "netInterface" && v4Type != "url" {
		v4Type = "url"
	}
	v6Url := strings.TrimSpace(cfg.DdnsIpv6Url)
	if v6Url == "" {
		v6Url = "https://6.ipw.cn"
	}
	v4Url := strings.TrimSpace(cfg.DdnsIpv4Url)
	if v4Url == "" {
		v4Url = "https://4.ipw.cn"
	}

	certJSON, _ := json.Marshal(certDomains)
	portsJSON, _ := json.Marshal(ports)
	v6JSON, _ := json.Marshal(v6Domains)
	v4JSON, _ := json.Marshal(v4Domains)

	pairs := map[string]string{
		"zone_name":              zone,
		"net_interface":          iface,
		"acme_email":             email,
		"cert_domains_json":      string(certJSON),
		"listen_ports_json":      string(portsJSON),
		"ikuai_endpoint":         strings.TrimSpace(cfg.IkuaiEndpoint),
		"webhook_url":            strings.TrimSpace(cfg.WebhookURL),
		"telegram_proxy_url":     strings.TrimSpace(cfg.TelegramProxyURL),
		"telegram_chat_id":       strings.TrimSpace(cfg.TelegramChatID),
		"ddns_interval_sec":      fmt.Sprintf("%d", cfg.DdnsIntervalSec),
		"ddns_ttl":               fmt.Sprintf("%d", cfg.DdnsTtl),
		"ddns_ipv6_enabled":      fmt.Sprintf("%t", cfg.DdnsIpv6Enabled),
		"ddns_ipv6_get_type":     v6Type,
		"ddns_ipv6_url":          v6Url,
		"ddns_ipv6_reg":          strings.TrimSpace(cfg.DdnsIpv6Reg),
		"ddns_ipv6_domains_json": string(v6JSON),
		"ddns_ipv4_enabled":      fmt.Sprintf("%t", cfg.DdnsIpv4Enabled),
		"ddns_ipv4_get_type":     v4Type,
		"ddns_ipv4_url":          v4Url,
		"ddns_ipv4_domains_json": string(v4JSON),
	}

	tx, err := s.db.Begin()
	if err != nil {
		return Settings{}, err
	}
	for k, v := range pairs {
		if _, err := tx.Exec(`INSERT INTO settings(key, value) VALUES(?, ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, k, v); err != nil {
			_ = tx.Rollback()
			return Settings{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Settings{}, err
	}
	return s.GetSettings()
}
