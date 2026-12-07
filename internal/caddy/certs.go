package caddy

import (
	"crypto/x509"
	"encoding/pem"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/yyhoworks/netgate/internal/store"
)

// InspectCertStatus parses the newest valid x509 certificate under Caddy's
// certificate storage directory, falling back to demo metadata if none exists.
func InspectCertStatus(caddyDataDir string, now time.Time) store.CertStatus {
	fallback := store.CertStatus{
		PrimaryDomain: "*.example.com",
		SanCount:      5,
		DaysRemaining: 68,
		ExpiresAt:     "2027-02-14",
		Issuer:        "Let's Encrypt · Cloudflare DNS-01",
		Source:        "demo",
	}
	if strings.TrimSpace(caddyDataDir) == "" {
		return fallback
	}

	var best *x509.Certificate
	_ = filepath.WalkDir(caddyDataDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".crt") {
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		cert := parseFirstLeafCert(raw)
		if cert == nil {
			return nil
		}
		if best == nil || cert.NotAfter.After(best.NotAfter) {
			best = cert
		}
		return nil
	})

	if best == nil {
		return fallback
	}

	primary := best.Subject.CommonName
	if len(best.DNSNames) > 0 {
		primary = best.DNSNames[0]
	}
	sanCount := len(best.DNSNames)
	if sanCount == 0 && primary != "" {
		sanCount = 1
	}
	days := int(math.Floor(best.NotAfter.Sub(now).Hours() / 24))
	if days < 0 {
		days = 0
	}
	issuer := best.Issuer.CommonName
	if issuer == "" {
		issuer = "ACME Issuer"
	}
	return store.CertStatus{
		PrimaryDomain: primary,
		SanCount:      sanCount,
		DaysRemaining: days,
		ExpiresAt:     best.NotAfter.Format("2006-01-02"),
		Issuer:        issuer,
		Source:        "x509",
	}
}

func parseFirstLeafCert(pemBytes []byte) *x509.Certificate {
	rest := pemBytes
	for len(rest) > 0 {
		var blk *pem.Block
		blk, rest = pem.Decode(rest)
		if blk == nil {
			break
		}
		if blk.Type != "CERTIFICATE" {
			continue
		}
		cert, err := x509.ParseCertificate(blk.Bytes)
		if err == nil && !cert.IsCA {
			return cert
		}
	}
	return nil
}
