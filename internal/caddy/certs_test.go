package caddy

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestInspectCertStatusParsesRealX509PEM(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

	// Empty dir -> demo fallback
	fb := InspectCertStatus(dir, now)
	if fb.Source != "demo" {
		t.Fatalf("expected demo fallback, got %+v", fb)
	}

	// Generate real leaf certificate PEM in nested Caddy folder
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("gen key: %v", err)
	}
	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(42),
		Subject:      pkix.Name{CommonName: "*.example.com"},
		NotBefore:    now.Add(-24 * time.Hour),
		NotAfter:     now.Add(75 * 24 * time.Hour),
		DNSNames:     []string{"*.example.com", "*.ipv6.example.com", "*.ipv4.example.com"},
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create cert: %v", err)
	}

	certDir := filepath.Join(dir, "certificates", "acme-v02", "wildcard_.example.com")
	if err := os.MkdirAll(certDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	certPath := filepath.Join(certDir, "wildcard_.example.com.crt")
	pemData := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	if err := os.WriteFile(certPath, pemData, 0o644); err != nil {
		t.Fatalf("write crt: %v", err)
	}

	got := InspectCertStatus(dir, now)
	if got.Source != "x509" || got.PrimaryDomain != "*.example.com" || got.SanCount != 3 || got.DaysRemaining != 75 {
		t.Fatalf("unexpected parsed x509 cert status: %+v", got)
	}
}
