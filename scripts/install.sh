#!/bin/sh
# NetGate Universal Installer for Alpine Linux (OpenRC) & Debian/Ubuntu (systemd)
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/yyhoworks/NetGate/main/scripts/install.sh | sh
#   curl -fsSL https://raw.githubusercontent.com/yyhoworks/NetGate/main/scripts/install.sh | sh -s -- --zone example.com --listen 0.0.0.0:8080 --with-engines
#
# Supported flags:
#   --version <tag>   Install a specific release tag (default: latest)
#   --listen <addr>   WebUI listen address (default: 0.0.0.0:8080)
#   --zone <domain>   Primary DNS zone (default: example.com)
#   --iface <name>    IPv6 network interface (default: auto-detect)
#   --proxy <url>     HTTP proxy used ONLY for downloading binaries
#   --with-engines    Also install upstream Caddy (Cloudflare), Natter, and ddns-go
#   --seed-demo       Seed demo records on first empty database
#   --uninstall       Remove NetGate binary & service (keeps /opt/netgate/data)
#   --purge           With --uninstall, also remove /opt/netgate/data & etc
#   -h, --help        Show help

set -eu

REPO="yyhoworks/NetGate"
ROOT="/opt/netgate"
VERSION="latest"
LISTEN="0.0.0.0:8080"
ZONE="example.com"
IFACE=""
PROXY=""
WITH_ENGINES="0"
SEED_DEMO="false"
UNINSTALL="0"
PURGE="0"

log()  { printf '[NetGate] %s\n' "$*"; }
warn() { printf '[NetGate][WARN] %s\n' "$*" >&2; }
die()  { printf '[NetGate][ERROR] %s\n' "$*" >&2; exit 1; }

usage() {
  sed -n '2,19p' "$0" 2>/dev/null || cat <<'EOF'
NetGate Universal Installer (Alpine OpenRC & Debian/Ubuntu systemd)
Options:
  --version <tag>   Release tag (default: latest)
  --listen <addr>   Listen address (default: 0.0.0.0:8080)
  --zone <domain>   Primary DNS zone (default: example.com)
  --iface <name>    IPv6 interface (default: auto-detect)
  --proxy <url>     Optional HTTP proxy for downloads only
  --with-engines    Install Caddy (Cloudflare), Natter, and ddns-go
  --seed-demo       Seed sanitized demo rules on empty DB
  --uninstall       Uninstall binary and service
  --purge           With --uninstall, delete /opt/netgate/data and /opt/netgate/etc
EOF
  exit 0
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --version)      VERSION="$2"; shift 2 ;;
    --listen)       LISTEN="$2"; shift 2 ;;
    --zone)         ZONE="$2"; shift 2 ;;
    --iface)        IFACE="$2"; shift 2 ;;
    --proxy)        PROXY="$2"; shift 2 ;;
    --with-engines) WITH_ENGINES="1"; shift ;;
    --seed-demo)    SEED_DEMO="true"; shift ;;
    --uninstall)    UNINSTALL="1"; shift ;;
    --purge)        PURGE="1"; shift ;;
    -h|--help)      usage ;;
    *)              die "Unknown option: $1 (use --help)" ;;
  esac
done

[ "$(id -u)" -eq 0 ] || die "Please run as root (or via sudo sh)"

detect_arch() {
  case "$(uname -m)" in
    x86_64|amd64)  echo "amd64" ;;
    aarch64|arm64) echo "arm64" ;;
    *) die "Unsupported CPU architecture: $(uname -m) (only amd64/arm64 supported)" ;;
  esac
}

detect_init() {
  if command -v rc-service >/dev/null 2>&1 && [ -d /etc/init.d ]; then
    echo "openrc"
  elif command -v systemctl >/dev/null 2>&1 && [ -d /etc/systemd/system ]; then
    echo "systemd"
  else
    die "Unsupported init system: requires Alpine OpenRC or Debian/Ubuntu systemd"
  fi
}

detect_iface() {
  if [ -n "$IFACE" ]; then
    echo "$IFACE"
    return
  fi
  detected="$(ip route show default 2>/dev/null | awk '{for(i=1;i<=NF;i++) if($i=="dev") {print $(i+1); exit}}')"
  if [ -n "$detected" ]; then
    echo "$detected"
  else
    echo "eth0"
  fi
}

dl() {
  url="$1"
  out="$2"
  if command -v curl >/dev/null 2>&1; then
    if [ -n "$PROXY" ]; then
      curl -fsSL --retry 3 -x "$PROXY" -o "$out" "$url"
    else
      curl -fsSL --retry 3 -o "$out" "$url"
    fi
  elif command -v wget >/dev/null 2>&1; then
    if [ -n "$PROXY" ]; then
      http_proxy="$PROXY" https_proxy="$PROXY" wget -qO "$out" "$url"
    else
      wget -qO "$out" "$url"
    fi
  else
    die "Neither curl nor wget found. Please install curl first."
  fi
}

do_uninstall() {
  INIT_SYS="$(detect_init)"
  log "Uninstalling NetGate (init=$INIT_SYS)..."
  if [ "$INIT_SYS" = "openrc" ]; then
    rc-service netgate stop 2>/dev/null || true
    rc-update del netgate default 2>/dev/null || true
    rm -f /etc/init.d/netgate
  else
    systemctl disable --now netgate 2>/dev/null || true
    rm -f /etc/systemd/system/netgate.service
    systemctl daemon-reload 2>/dev/null || true
  fi
  rm -f "$ROOT/bin/netgate"
  if [ "$PURGE" = "1" ]; then
    rm -rf "$ROOT" /var/log/netgate
    log "Removed $ROOT and /var/log/netgate completely."
  else
    log "Removed binary & service. Preserved $ROOT/data and $ROOT/etc (pass --purge to wipe)."
  fi
  exit 0
}

[ "$UNINSTALL" = "1" ] && do_uninstall

ARCH="$(detect_arch)"
INIT_SYS="$(detect_init)"
IFACE="$(detect_iface)"
log "Detected arch=$ARCH init=$INIT_SYS iface=$IFACE"

if [ "$VERSION" = "latest" ]; then
  TMP_META="/tmp/netgate-release-meta.json"
  dl "https://api.github.com/repos/$REPO/releases/latest" "$TMP_META"
  VERSION="$(sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$TMP_META" | head -n 1)"
  rm -f "$TMP_META"
  [ -n "$VERSION" ] || die "Failed to resolve latest release tag from GitHub"
fi
log "Target release: $VERSION"

mkdir -p "$ROOT/bin" "$ROOT/data/gen" "$ROOT/data/backup" "$ROOT/data/caddy" "$ROOT/etc" "$ROOT/run" /var/log/netgate

BIN_NAME="netgate-linux-$ARCH"
BASE_URL="https://github.com/$REPO/releases/download/$VERSION"
TMP_BIN="/tmp/$BIN_NAME.$$"
TMP_SUM="/tmp/netgate-sums.$$"

log "Downloading $BIN_NAME..."
dl "$BASE_URL/$BIN_NAME" "$TMP_BIN"
dl "$BASE_URL/SHA256SUMS.txt" "$TMP_SUM"

if command -v sha256sum >/dev/null 2>&1; then
  EXPECTED="$(awk -v f="$BIN_NAME" '$2==f {print $1; exit}' "$TMP_SUM")"
  ACTUAL="$(sha256sum "$TMP_BIN" | awk '{print $1}')"
  if [ -n "$EXPECTED" ] && [ "$EXPECTED" != "$ACTUAL" ]; then
    rm -f "$TMP_BIN" "$TMP_SUM"
    die "SHA-256 mismatch for $BIN_NAME (expected $EXPECTED, got $ACTUAL)"
  fi
  log "SHA-256 verified OK."
fi
rm -f "$TMP_SUM"

chmod 0755 "$TMP_BIN"
mv "$TMP_BIN" "$ROOT/bin/netgate"
log "Installed $("$ROOT/bin/netgate" --version 2>&1 || echo "$VERSION")"

install_engines() {
  log "Installing upstream engines (Caddy + Cloudflare DNS, Natter, ddns-go)..."
  dl "https://caddyserver.com/api/download?os=linux&arch=$ARCH&p=github.com/caddy-dns/cloudflare" "$ROOT/bin/caddy.new"
  chmod 0755 "$ROOT/bin/caddy.new"
  mv "$ROOT/bin/caddy.new" "$ROOT/bin/caddy"
  log "Installed Caddy: $("$ROOT/bin/caddy" version 2>&1 | head -n 1)"

  dl "https://raw.githubusercontent.com/MikeWang000000/Natter/master/natter.py" "$ROOT/bin/natter.py.new"
  chmod 0755 "$ROOT/bin/natter.py.new"
  mv "$ROOT/bin/natter.py.new" "$ROOT/bin/natter.py"
  log "Installed Natter script at $ROOT/bin/natter.py"

  DDNS_VER="6.18.0"
  DDNS_ARCH="$ARCH"
  [ "$ARCH" = "amd64" ] && DDNS_ARCH="x86_64"
  TMP_DDNS="/tmp/ddns-go.$$.tar.gz"
  dl "https://github.com/jeessy2/ddns-go/releases/download/v${DDNS_VER}/ddns-go_${DDNS_VER}_linux_${DDNS_ARCH}.tar.gz" "$TMP_DDNS"
  tar -xzf "$TMP_DDNS" -C /tmp ddns-go
  chmod 0755 /tmp/ddns-go
  mv /tmp/ddns-go "$ROOT/bin/ddns-go"
  rm -f "$TMP_DDNS"
  log "Installed ddns-go: $("$ROOT/bin/ddns-go" -v 2>&1 | head -n 1)"
}

if [ "$WITH_ENGINES" = "1" ]; then
  install_engines
fi

# Generate /opt/netgate/etc/secrets.env once (never overwrite existing secrets!)
ENV_FILE="$ROOT/etc/secrets.env"
if [ ! -f "$ENV_FILE" ]; then
  cat > "$ENV_FILE" <<EOF
# NetGate Runtime Config & Secrets (0600)
# Edit this file and restart NetGate to apply changes.
NETGATE_LISTEN="$LISTEN"
NETGATE_ZONE="$ZONE"
NETGATE_IFACE="$IFACE"
NETGATE_ROOT="$ROOT/data"
NETGATE_CADDY_BIN="$ROOT/bin/caddy"
NETGATE_NATTER_BIN="$ROOT/bin/natter.py"
NETGATE_DDNS_BIN="$ROOT/bin/ddns-go"
NETGATE_RELOAD_CADDY="false"
NETGATE_SEED_DEMO="$SEED_DEMO"

# Optional API Bearer Token (leave empty for trusted LAN; recommended if exposed)
NETGATE_ADMIN_TOKEN=""
NETGATE_HOOK_TOKEN=""

# Cloudflare API Token (40 chars, Zone:DNS:Edit)
CF_API_TOKEN=""

# Optional Telegram Bot notifications
TG_BOT_TOKEN=""
TG_CHAT_ID=""
EOF
  chmod 0600 "$ENV_FILE"
  log "Created config file: $ENV_FILE (0600)"
else
  log "Preserved existing config: $ENV_FILE"
fi

if [ "$INIT_SYS" = "openrc" ]; then
  cat > /etc/init.d/netgate <<'EOF'
#!/sbin/openrc-run
description="NetGate Control Plane"
supervisor=supervise-daemon
command="/opt/netgate/bin/netgate"
command_args="serve"
export GOGC="40"
export GOMEMLIMIT="32MiB"
respawn_delay=2
respawn_max=0
output_log="/var/log/netgate/netgate.log"
error_log="/var/log/netgate/netgate.log"

depend() {
	need net
}

start_pre() {
	checkpath -d -m 0755 /var/log/netgate /opt/netgate/run /opt/netgate/data/gen /opt/netgate/data/backup /opt/netgate/data/caddy
	if [ -f /opt/netgate/etc/secrets.env ]; then
		set -a
		. /opt/netgate/etc/secrets.env
		set +a
	fi
}
EOF
  chmod 0755 /etc/init.d/netgate
  rc-update add netgate default >/dev/null 2>&1 || true
  rc-service netgate restart
  SVC_RESTART="rc-service netgate restart"
  SVC_LOGS="tail -f /var/log/netgate/netgate.log"
else
  cat > /etc/systemd/system/netgate.service <<'EOF'
[Unit]
Description=NetGate Control Plane
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
Environment=GOGC=40
Environment=GOMEMLIMIT=32MiB
EnvironmentFile=-/opt/netgate/etc/secrets.env
ExecStart=/opt/netgate/bin/netgate serve
Restart=always
RestartSec=2
LimitNOFILE=65535
MemoryMax=64M

[Install]
WantedBy=multi-user.target
EOF
  systemctl daemon-reload
  systemctl enable --now netgate
  systemctl restart netgate
  SVC_RESTART="systemctl restart netgate"
  SVC_LOGS="journalctl -u netgate -f"
fi

LAN_IP="$(ip -4 route get 1.1.1.1 2>/dev/null | awk '{for(i=1;i<=NF;i++) if($i=="src") {print $(i+1); exit}}' || true)"
[ -n "$LAN_IP" ] || LAN_IP="127.0.0.1"
PORT="${LISTEN##*:}"

cat <<EOF

========================================================================
  NetGate $VERSION installed successfully!
========================================================================
  WebUI URL   : http://$LAN_IP:$PORT
  Config File : $ENV_FILE
  Data Root   : $ROOT/data
  Restart Cmd : $SVC_RESTART
  View Logs   : $SVC_LOGS

  Next Steps:
    1. Edit $ENV_FILE (set NETGATE_ZONE & CF_API_TOKEN)
    2. Run: $SVC_RESTART
    3. Open WebUI in browser to add reverse proxies / tunnels / backups
    4. Full guide: https://github.com/$REPO/blob/main/docs/CONFIGURATION.md
========================================================================
EOF
