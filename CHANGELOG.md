# Changelog

All notable changes to NetGate are documented in this file.

## [v0.1.1] - 2026-12-07

### Added
- **Universal One-Line Installer (`scripts/install.sh`)**: POSIX `sh` installer supporting both **Alpine Linux (OpenRC)** and **Debian / Ubuntu (systemd)** on `amd64` / `arm64`, with automatic SHA-256 verification, `--proxy`, `--with-engines` (Caddy + Cloudflare DNS, Natter, ddns-go), `--zone`, `--listen`, and `--uninstall [--purge]`.
- **Unified Env-Driven Configuration**: `cmd/netgate` now reads `NETGATE_ROOT`, `NETGATE_LISTEN`, `NETGATE_ZONE`, `NETGATE_IFACE`, `NETGATE_CADDY_BIN`, `NETGATE_NATTER_BIN`, `NETGATE_DDNS_BIN`, `NETGATE_RELOAD_CADDY`, and `NETGATE_SEED_DEMO` directly from `/opt/netgate/etc/secrets.env` so editing one file configures everything without modifying service scripts.
- **Systemd Templates & Full Config Guide**: Added `deploy/systemd/{netgate,caddy,ddns-go,natter@}.service`, `deploy/secrets.env.example`, and step-by-step configuration handbook `docs/CONFIGURATION.md`, plus copy-paste quick-install instructions in `README.md`.

## [v0.1.0] - 2026-12-07

### Added
- **Go Single-Binary Control Plane (`CGO_ENABLED=0`)**:
  - Pure-Go SQLite (WAL) intent store (`internal/store`) separating user intent from generated runtime configs in `data/gen/`.
  - Atomic `Caddyfile` renderer & validator (`internal/caddy`) supporting dual-port `:443 / :6888`, `--zone` wildcard coverage (`*.<zone>`, `*.ipv6.<zone>`), preset directives (`flush_interval -1`, `tls_insecure_skip_verify`), strict directive-injection protection, and 30-minute temporary admin entry auto-expiry.
  - Real Caddy x509 PEM certificate parser (`internal/caddy/certs.go`) for expiration days, SAN count, and issuer inspection.
  - `ddns-go` YAML renderer (`internal/ddns`) with YAML-quoted wildcard domains, masked preview, and local global IPv6 interface detection.
  - Idempotent STUN port-change pipeline (`internal/pipeline`) with Cloudflare v4 A/TXT upsert, jump-host Webhook (scheme-checked, redirect-disabled), and proxy-scoped Telegram notifications (`internal/integration/{cloudflare,notify}`).
  - Online SQLite `VACUUM INTO` backup ring (`internal/updater/backup.go`, 20-snapshot retention + automatic pre-restore safety snapshot) and streaming SHA-256 atomic binary replacement with automatic rollback (`internal/updater/engines.go`).
  - Optional Bearer/header token authentication (`NETGATE_ADMIN_TOKEN`, `NETGATE_HOOK_TOKEN`) for LAN deployments.
- **Embedded Vue 3.5 + TypeScript WebUI (`web/`)**:
  - Solid Light & Dark precision UI (`DESIGN.md`) with 6-section sidebar, collapsible `72px` icon rail, equal-height 12-column Bento dashboard, service presets drawer, sanitized WireGuard/Shadowsocks/HTTPS export modal with QR code, readable disabled states, narrow settings forms, and `useUnsavedGuard`.
  - Strict 5-layer unidirectional architecture enforced by automated guardrails (`web/scripts/check-guardrails.mjs`, `vi-guard.mjs`, `orphan-modules.mjs`) and OpenAPI code generation (`docs/api/openapi.yaml`).
- **Alpine 256MB Deployment Templates (`deploy/openrc/`)**:
  - OpenRC `supervise-daemon` templates with `GOMEMLIMIT` / `GOGC` tuning verified at `11 MB` live RSS on Alpine Linux.
