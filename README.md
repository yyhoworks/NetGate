<p align="center">
  <img src="assets/logo.png" alt="NetGate Logo" width="88" height="88" style="border-radius: 18px;" />
</p>

<h1 align="center">NetGate</h1>

<p align="center">
  轻量、模块化、支持三内核独立升级的家庭网络外网入口控制面<br />
  <strong>Go + Vue 3.5 单二进制 · 实测 11 MB 常驻内存 · 适配 256MB Alpine Linux（零 Docker）</strong>
</p>

---

## 核心架构（不造轮子，三内核零魔改）

- **反向代理与泛域名 TLS**：编排上游原版 `Caddy v2`（双端口 `:443 / :6888` + Cloudflare DNS-01 自动续期 + 临时管理入口 30 分钟自动回收）
- **STUN NAT1 打洞直通**：编排上游原版 `Natter` 纯保活 + 路由器静态内核 DNAT 直通目标主机（零用户态流量折返），内建幂等端口变动回调管道（Cloudflare A/TXT + Webhook + Telegram 独立代理通知）
- **动态域名同步**：编排上游原版 `ddns-go`（本机全局 IPv6 AAAA）+ STUN 回调（IPv4 A/TXT），统一维护一份 Cloudflare 凭据
- **控制面与前端**：Go (`CGO_ENABLED=0`) 单二进制内嵌 `Vue 3.5 + TypeScript + Vite` 静态前端（纯语义实色 CSS，支持亮/暗双主题，零 Tailwind / 零重型 UI 库）
- **在线热备份与原子替换**：SQLite WAL 在线 `VACUUM INTO` 热备份 + 事务表回滚（自动留存回滚前保护快照）+ 上游二进制 SHA-256 流式校验与原子替换回滚

## 快速开始

### 1. 本地体验（沙箱演示模式）

```bash
# 下载对应平台 Release 二进制或本地编译
./netgate serve --root ./data --listen 127.0.0.1:8080 --seed-demo
```

浏览器打开 `http://127.0.0.1:8080`。

### 2. Alpine Linux 256MB 节点部署

推荐全量自包含根目录 `/opt/netgate/{bin,data,etc,run}`，直接使用仓库内 [deploy/openrc/](deploy/openrc/) 模板（已配置 `supervise-daemon` 与 `GOMEMLIMIT` / `GOGC` 防 OOM）：

```bash
# 生产或局域网暴露监听时，强烈建议在 /opt/netgate/etc/secrets.env 配置鉴权与凭据（0600 权限）
NETGATE_ADMIN_TOKEN=<your-strong-admin-token>
NETGATE_HOOK_TOKEN=<your-strong-hook-token>
CF_API_TOKEN=<your-cloudflare-40char-token>
```

> **安全说明**：默认监听 `127.0.0.1:8080`；如需对局域网开放管理口（例如 `--listen 192.168.1.12:8080`），请设置 `NETGATE_ADMIN_TOKEN`（Bearer Token 鉴权）与 `NETGATE_HOOK_TOKEN`（STUN 回调鉴权）。

## 开发与全仓门禁

```bash
# 前端门禁（反屎山架构/样式机审 + vue-tsc + 单测 + 构建）
cd web && npm ci && npm run verify

# 后端校验与单测
go vet ./...
go test ./...

# Windows 一键全仓验证（含 Linux amd64 静态交叉编译）
powershell -File scripts/verify.ps1
```

## 工程文档

- 开发与 AI 协作总纲：[AGENTS.md](AGENTS.md)
- 视觉规范与 Token 体系：[DESIGN.md](DESIGN.md)
- 分层架构与 Alpine 运行态：[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
- 反屎山工程红线与门禁：[docs/ENGINEERING-RULES.md](docs/ENGINEERING-RULES.md)
- OpenAPI 单一契约：[docs/api/openapi.yaml](docs/api/openapi.yaml)
- 离线交互原型：[docs/ui-prototype.html](docs/ui-prototype.html)
- 更新日志：[CHANGELOG.md](CHANGELOG.md)

## 开源许可

本项目采用 [MIT License](LICENSE) 开源。
