# NetGate 安装与配置指南（Alpine / Debian / Ubuntu）

本指南覆盖从零安装、填写配置文件、联动三内核（Caddy / Natter / ddns-go）到日常运维的完整步骤。

---

## 一、一键安装（自动识别 Alpine OpenRC 与 Debian/Ubuntu systemd）

支持 `x86_64 (amd64)` 与 `aarch64 (arm64)`，下载后自动校验 `SHA256SUMS.txt` 并注册系统服务。

### 1. 标准安装（仅安装 NetGate 控制面）

**Alpine Linux（以 `root` 执行，如无 `curl` 先 `apk add curl ca-certificates`）**：
```sh
curl -fsSL https://raw.githubusercontent.com/yyhoworks/NetGate/main/scripts/install.sh | sh
```

**Debian / Ubuntu**：
```bash
curl -fsSL https://raw.githubusercontent.com/yyhoworks/NetGate/main/scripts/install.sh | sudo sh
```

### 2. 全家桶安装（同时拉取上游 Caddy + Cloudflare 插件、Natter、ddns-go）

```sh
# Alpine (root)
curl -fsSL https://raw.githubusercontent.com/yyhoworks/NetGate/main/scripts/install.sh | sh -s -- --zone example.com --with-engines

# Debian / Ubuntu
curl -fsSL https://raw.githubusercontent.com/yyhoworks/NetGate/main/scripts/install.sh | sudo sh -s -- --zone example.com --with-engines
```

### 3. 常用安装参数

| 参数 | 说明 | 示例 |
| :--- | :--- | :--- |
| `--zone <域名>` | 主域名（生成 `*.<域名>` 与 `*.ipv6.<域名>`） | `--zone example.com` |
| `--listen <地址>` | Web 控制台监听地址（默认 `0.0.0.0:8080`） | `--listen 192.168.1.12:8080` |
| `--iface <网卡>` | 本机公网 IPv6 所在网卡（默认自动识别默认路由网卡） | `--iface eth0` |
| `--proxy <地址>` | 仅用于下载二进制的临时 HTTP 代理（不写入系统环境） | `--proxy http://192.168.1.3:7890` |
| `--with-engines` | 一并下载官方 Caddy(CF)、Natter、ddns-go 到 `/opt/netgate/bin/` | `--with-engines` |
| `--seed-demo` | 首次空库写入脱敏演示数据（适合体验，生产不要加） | `--seed-demo` |
| `--version <tag>` | 指定版本安装或降级 | `--version v0.1.1` |
| `--uninstall` | 卸载二进制与服务（默认保留 `/opt/netgate/data`；加 `--purge` 全清） | `--uninstall` |

---

## 二、零终端配置：直接在 Web 控制台完成（推荐）

安装完后直接打开 `http://<节点内网IP>:8080`：
1. 进入 **「系统设置 → 基础与凭据」**：直接填写 **主域名**、**Cloudflare API Token**（`Zone → DNS → Edit`，40 位；保存时写入 `0600` 权限 `/opt/netgate/data/secrets.env`，绝不回显明文并**免重启热生效**）、**IPv6 网卡名**、**爱快地址**与 **Webhook**；
2. 进入 **「系统设置 → 通知渠道」**：直接配置 **Telegram Bot Token / Chat ID / 代理地址**；
3. **Lucky 老用户迁移**：进入 **「系统设置 → 从 Lucky 导入」**，输入现网 Lucky 地址（含端口及安全入口）与临时 `OpenToken`，点击 **「1. 读取并预览」** 核对后点击 **「2. 确认安全导入」**（默认勾选全部导入为停用态且导入前自动打快照，100% 不影响现网）；
4. **手动管理规则**：在 **「反向代理」** 点 `+ 新增反代`（含常用服务预设），在 **「打洞直通」** 点 `+ 新增通道`。

> 如需通过命令行或部署脚本统一管理启动参数（如监听端口、`NETGATE_ADMIN_TOKEN` 鉴权开关等），也可直接编辑 `/opt/netgate/etc/secrets.env`（完整模板见 [deploy/secrets.env.example](../deploy/secrets.env.example)）：

```sh
vi /opt/netgate/etc/secrets.env
```

关键字段说明：

| 变量名 | 是否必填 | 说明 |
| :--- | :---: | :--- |
| `NETGATE_ZONE` | 必填 | 你的主域名，如 `example.com`（同时作用于 Caddy 泛域名证书、DDNS、STUN 回调） |
| `CF_API_TOKEN` | 必填 | Cloudflare 40 位 API Token（需在 Cloudflare 后台申请 **`Zone → DNS → Edit`** 权限） |
| `NETGATE_LISTEN` | 可选 | 控制台监听地址，默认 `0.0.0.0:8080`（仅本机可写 `127.0.0.1:8080`） |
| `NETGATE_IFACE` | 可选 | 本机公网 IPv6 网卡名（可用 `ip -6 addr` 查看，常见 `eth0` / `ens18`） |
| `NETGATE_RELOAD_CADDY` | 可选 | 启停 Caddy 之前先保持 `false`；待 Caddy 正常运行后改为 `true` 即可保存规则秒级热重载 |
| `NETGATE_ADMIN_TOKEN` | 推荐 | 管理 API 的 Bearer Token；留空则局域网免鉴权，若暴露到非信任网段务必配置 |
| `NETGATE_HOOK_TOKEN` | 可选 | STUN 端口回调专用 Token（请求 `/api/v1/tunnels/hook` 时携带 `X-NetGate-Hook-Token`） |
| `TG_BOT_TOKEN` / `TG_CHAT_ID` | 可选 | Telegram 端口变更通知凭据（代理地址在 WebUI「系统设置 → 通知渠道」中填写） |

改完保存后重启 NetGate 即生效：

```sh
# Alpine
rc-service netgate restart

# Debian / Ubuntu
sudo systemctl restart netgate
```

---

## 三、在 Web 控制台完成业务配置

浏览器打开 `http://<节点内网IP>:8080`：

### 1. 配置反向代理（`反向代理` 页）
1. 点击右上角 **「+ 新增反代」**，可直接点选预设（`Emby` / `PVE 宿主机` / `群晖 NAS` / `爱快路由` / `qBittorrent` / `自定义`），自动注入 WebSocket、跳过自签 TLS 校验等参数；
2. 点击 **「查看 Caddyfile」** 确认生成的 `/opt/netgate/data/gen/Caddyfile` 无误；
3. 管理类入口（PVE / NAS / 路由器）建议默认停用，需要时在 **「仪表盘」** 点 **「临时开 30m」**，到期后 NetGate 后台会自动回收并重载 Caddy。

### 2. 启用三内核服务（Caddy & ddns-go）
先确认 `/opt/netgate/data/gen/Caddyfile` 与 `/opt/netgate/data/gen/ddns-go.yaml` 已生成，再按系统复制对应服务模板启动：

**Alpine (OpenRC)**：
```sh
cp deploy/openrc/caddy /etc/init.d/caddy
cp deploy/openrc/ddns-go /etc/init.d/ddns-go
chmod 0755 /etc/init.d/caddy /etc/init.d/ddns-go
rc-update add caddy default && rc-update add ddns-go default
rc-service caddy start && rc-service ddns-go start
```

**Debian / Ubuntu (systemd)**：
```bash
sudo cp deploy/systemd/caddy.service /etc/systemd/system/
sudo cp deploy/systemd/ddns-go.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now caddy ddns-go
```

随后把 `/opt/netgate/etc/secrets.env` 里的 `NETGATE_RELOAD_CADDY` 改为 `"true"` 并重启 `netgate`。

### 3. STUN 打洞 + 路由器静态内核 DNAT（零折返推荐架构）
1. **在主路由（如爱快 / OpenWrt）配置静态端口映射（DNAT）**：
   - 将固定外网端口（例如 TCP `18888`、TCP `23000`、UDP `25000`）**直接映射到真实目标主机**（例如 Caddy `:6888`、代理服务端口、WireGuard `:50000`），流量走路由器内核直通，不经过 NetGate 折返。
2. **在本机用 Natter 对同一固定端口做纯保活**（不加 `-m/-t/-p` 转发参数），并用 `-e` 回调通知 NetGate：
   ```sh
   # 示例：/opt/netgate/bin/hook-web.sh（Natter 传入参数：$1=协议 $4=公网IP $5=公网端口）
   #!/bin/sh
   curl -fsS -X POST http://127.0.0.1:8080/api/v1/tunnels/hook \
     -H "Content-Type: application/json" \
     -H "X-NetGate-Hook-Token: ${NETGATE_HOOK_TOKEN:-}" \
     -d "{\"tunnelId\":\"web\",\"protocol\":\"$(echo "$1" | tr '[:lower:]' '[:upper:]')\",\"publicIp\":\"$4\",\"publicPort\":$5}"
   ```
   NetGate 收到回调后自动完成幂等去重 → 更新 Cloudflare `A/TXT` → 跳板机 Webhook → Telegram 通知。

---

## 四、日常运维命令速查

| 场景 | Alpine (OpenRC) | Debian / Ubuntu (systemd) |
| :--- | :--- | :--- |
| 查看状态 | `rc-service netgate status` | `systemctl status netgate` |
| 重启服务 | `rc-service netgate restart` | `systemctl restart netgate` |
| 查看实时日志 | `tail -f /var/log/netgate/netgate.log` | `journalctl -u netgate -f` |
| 在线升级 NetGate | 重新执行一键安装脚本（自动保留配置与数据） | 重新执行一键安装脚本（自动保留配置与数据） |
| 备份与回滚 | WebUI「系统设置 → 备份恢复」一键打快照/回滚 | WebUI「系统设置 → 备份恢复」一键打快照/回滚 |
