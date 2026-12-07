# Changelog

All notable changes to NetGate are documented in this file.

## [v0.4.0] - 2026-12-07

### Added
- **Global One-Click Screenshot Privacy Masking (`usePrivacyMode` & `adapters/privacy.ts`)**:
  - Added a persistent topbar **「隐藏隐私 / 隐私已隐藏」** toggle in `App.vue` that redacts domains, compressed/full/bracketed/IPv4-mapped IPv6 addresses, public STUN endpoints, LAN upstream targets, ACME email, router/Webhook/proxy URLs (including paths & query tokens), Telegram Chat ID, Lucky import previews, YAML/Caddyfile previews, export snippets, and toast notifications in one click.
  - Automatically hides client QR codes and locks sensitive edit modals while privacy mode is active to prevent accidental plaintext leaks or masked-value saves.
- **Reusable Domain Chip Editor & LAN HTTP Clipboard Fallback**:
  - Added `DomainChipInput.vue` with Enter/comma/space/paste tokenization, IME composition protection (`isComposing`), and selection-aware paste replacement.
  - Added `useClipboard.ts` (`copyTextSafely`) with `document.execCommand('copy')` fallback for non-HTTPS LAN origins and honest error feedback.

### Changed
- **Unified Centered Compact Modals (Retired All Slide-Over Drawers)**:
  - Replaced `ProxyDrawer.vue` and `TunnelDrawer.vue` with centered, content-height-adaptive `ProxyModal.vue`, `TunnelModal.vue`, and `DdnsEditModal.vue` featuring `.sw` switch option rows, accessible labels, and `Esc` dismissal.
  - Upgraded `tokens.css` with explicit input-surface contrast tokens (`--line-input`, `--inp-well`, `--inp-surface`, `--shadow-input`, `.layer-pill`) so editable inputs are unmistakably distinct from read-only telemetry across Light and Dark themes.
- **Full 6-Page Layout & Interaction Refinements**:
  - **Overview (`OverviewPage`)**: Aligned Rows 1–3 onto a single `8:4` vertical grid axis; prioritized enabled tunnels with a 3-tile disabled preview (no empty void) synchronized with live `natter` engine state; added collapsible Natter rows in DDNS summary and log category filters.
  - **DDNS (`DdnsPage`)**: Rebuilt as a 3-layer view-first layout (`DdnsTelemetryStrip` + task summary rows with serialized `.sw` toggles & centered modal editing + source-filtered Cloudflare reconciliation); moved global `TTL` / sync interval out of IPv4 into global strategy and fixed IPv4 `netInterface` field switching.
  - **Certificates (`CertsPage`) & Settings (`SettingsPage`)**: Rebuilt Certificates as a symmetric `6:6` read-only/editable split with lossless multi-port round-tripping and local footer actions; balanced Settings credentials/notification tabs into `7:5` columns.

## [v0.3.0] - 2026-12-07

### Added
- **Full WebUI Configuration Parity (Reverse Proxy, DDNS, STUN Tunnels, TLS Certs, Connectivity Tests)**:
  - **Reverse Proxy (`ProxyPage` / `ProxyDrawer`)**: Added full rule editing, multi-host binding (`extraHosts`, e.g. dual-stack/API aliases per rule), category selection (`always` / `admin` / `other`), WebSocket & skip-TLS toggles, **LAN Only (`403`)** private-range ACL toggle, and automatic path-bearing upstream rewrite in `Caddyfile`.
  - **DDNS Configuration (`DdnsPage`)**: Added full editable DDNS task form directly on the DDNS page — IPv6 (`AAAA`) & IPv4 (`A`) enable switches, multi-line domain lists, acquisition mode (`netInterface` vs `url`), interface name, `ipv6reg`, TTL, and sync interval, atomically rendered to `data/gen/ddns-go.yaml` and dynamically reflected in the record overview.
  - **STUN Tunnels (`TunnelPage` / `TunnelDrawer`)**: Added full tunnel editing, per-tunnel STUN server (`stunServer`), per-tunnel Cloudflare `A` / `TXT` domain lists, Webhook & Telegram toggles, custom notification template (`#{ip}`, `#{port}`, `#{ipAddr}`), and Lucky-compatible GET placeholder Webhook dispatch in `internal/integration/notify`.
  - **TLS Certificates (`CertsPage`)**: Added editable ACME email (`acmeEmail`), wildcard SAN domain list (`certDomains`), and HTTPS listen ports (`listenPorts`, default `443, 6888`) with instant `Caddyfile` validation.
  - **System Utilities (`SettingsPage`)**: Added read-only Cloudflare Zone connectivity test (`POST /api/v1/settings/test-cloudflare`), Telegram test message (`POST /api/v1/settings/test-telegram`), and one-click clear rules with automatic backup (`POST /api/v1/system/clear-demo`).

## [v0.2.1] - 2026-12-07

### Fixed
- **Caddy Secret Synchronization**: Updated `deploy/openrc/caddy` and `deploy/systemd/caddy.service` to load both `/opt/netgate/etc/secrets.env` and WebUI-managed `/opt/netgate/data/secrets.env` so `CF_API_TOKEN` saved in the browser takes effect automatically for Caddy ACME.
- **Safe Lucky Import & Validation Hardening**:
  - Guarded `POST /api/v1/import/lucky/apply` against wiping existing rules when Lucky returns zero parsed rules; invalidated stale preview tables in `LuckyImportPanel.vue` whenever form options change.
  - Added strict hostname/interface validation in `store.SaveSettings`, newline/control-character rejection in `SecretVault.SetMany`, error propagation on Caddy/ddns-go hot-apply in `PUT /api/v1/settings`, and SQLite-first `TelegramChatID` resolution in `pipeline`.

## [v0.2.0] - 2026-12-07

### Added
- **Full Browser-Based Configuration (Zero SSH Required After Install)**:
  - Configure primary DNS zone (`zoneName`), IPv6 interface (`netInterface`), write-only `Cloudflare API Token`, `Telegram Bot Token` / `Chat ID` / HTTP proxy, and router/webhook endpoints directly from WebUI **「系统设置」**; secrets persist atomically into `0600` `<root>/secrets.env` (never echoed back to browser) and hot-apply immediately to Caddy, `ddns-go`, Cloudflare client, and STUN pipeline without restarting.
  - Added full STUN tunnel creation & deletion (`POST /api/v1/tunnels`, `DELETE /api/v1/tunnels/{id}`, `TunnelDrawer.vue`) in WebUI **「打洞直通」**.
- **UI One-Click Lucky Migration (`系统设置 → 从 Lucky 导入`)**:
  - Read-only preview (`POST /api/v1/import/lucky/preview`) and safe idempotent import (`POST /api/v1/import/lucky/apply`) via Lucky's official `OpenToken` API (token used in memory only, never persisted or logged).
  - Defaults to `forceDisabled: true` (imported rules stay disabled so your live network is 100% unaffected) and automatically creates an online pre-import backup snapshot before writing SQLite.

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
