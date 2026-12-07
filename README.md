# NetGate

轻量、模块化、支持三内核独立升级的家庭网络外网入口控制面（Go + Vue 3.5 单二进制，适配 256MB 内存 Alpine Linux 节点，零 Docker 依赖）。

## 核心架构（不造轮子）

- **反向代理与泛域名 TLS**：原版 `Caddy v2`（双端口 `:443 / :6888` + Cloudflare DNS-01 自动续期）
- **STUN NAT1 打洞直通**：原版 `Natter` + 路由器内核 DNAT 直通（零用户态流量折返）
- **动态域名同步**：原版 `ddns-go`（本机公网 IPv6 AAAA）+ STUN 回调（IPv4 A / TXT）
- **控制面与前端**：Go 单二进制 + 内嵌 `Vue 3.5 + TypeScript + Vite` 静态前端（纯语义实色 CSS，支持亮/暗双主题）

## 工程文档

- 开发与 AI 协作总纲：[AGENTS.md](AGENTS.md)
- 视觉规范与 Token 体系：[DESIGN.md](DESIGN.md)
- 分层架构与 Alpine 运行态：[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
- 反屎山工程红线与门禁：[docs/ENGINEERING-RULES.md](docs/ENGINEERING-RULES.md)
- OpenAPI 单一契约：[docs/api/openapi.yaml](docs/api/openapi.yaml)
- 离线交互原型：[docs/ui-prototype.html](docs/ui-prototype.html)

## 快速验证

```bash
# 前端一键门禁（反屎山机审 + vue-tsc + 单测 + 构建）
cd web && npm ci && npm run verify

# 后端静态检查与单测
go vet ./...
go test ./...
```
