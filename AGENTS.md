# NetGate 开发指南（AI 与开发者必读）

> **开工前先读**：
> 1. 视觉设计系统与 Token 规范：[DESIGN.md](DESIGN.md)
> 2. 系统架构与五层依赖接缝：[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
> 3. **反屎山工程规章制度（红线与机审门禁）**：[docs/ENGINEERING-RULES.md](docs/ENGINEERING-RULES.md)
> 4. 技术选型与三内核整合说明：[docs/architecture-and-tech-stack.md](docs/architecture-and-tech-stack.md)
> 5. 接口单一契约：[docs/api/openapi.yaml](docs/api/openapi.yaml)
> 6. 交互原型基线：[docs/ui-prototype.html](docs/ui-prototype.html)
> 7. 动态交接状态（本地忽略）：若存在 `.review/HANDOFF.md` 或 `AGENTS.local.md`，开工前先读。

## 产品定位与运行约束

NetGate 是面向家庭局域网与低配 Alpine Linux 节点（典型 `1C / 256MB RAM / 2GB Disk`，无 Docker）的**轻量外网入口控制面**：
- **核心数据面不造轮子**：统一编排 3 个未魔改的上游原版二进制 —— `Caddy v2`（双端口 `:443 / :6888` 反向代理 + ACME DNS-01 泛域名证书）、`Natter`（纯 STUN NAT1 保活 + 路由器内核 DNAT 直通零折返）、`ddns-go`（本机公网 IPv6 AAAA 同步）；
- **单二进制嵌入式前端**：Go 后端 + `Vue 3.5 + TypeScript + Vite` 静态前端（`//go:embed`），运行态无需 Node.js；
- **全量自包含部署**：运行根目录收拢在 `/opt/netgate/{bin,data,data/gen,backup,run}`，进程由 Alpine OpenRC `supervise-daemon` 托管，所有 Go 进程强制配置 `GOMEMLIMIT` 与 `GOGC`。

## 绝对不可违背的 8 条铁律

1. **优先复用成熟上游与轻量开源库，拒绝重复造轮子**：
   - 数据面严禁手写 HTTP 代理、TLS ACME 状态机、STUN 协议栈或 DDNS 客户端，一律调用上游原版二进制；
   - 前端优先复用轻量、许可证兼容（MIT / ISC / Apache-2.0）的成熟库：`@lucide/vue`（图标）、`openapi-fetch` + `openapi-typescript`（强类型 API 客户端）、`qrcode`（客户端连接二维码）、按需 `@tanstack/vue-table`；严禁引入 Tailwind / AntD / Element 等重型 UI 框架。
2. **严守前端五层单向依赖**：
   - `web/src/theme/` 与 `web/src/widgets/` 严禁反向导入 `src/api/`、`src/stores/`、`src/adapters/`、`src/pages/`；
   - 所有纯业务逻辑（服务预设生成、客户端连接导出、倒计时/状态聚合）收拢至 `web/src/adapters/` 并强制配齐单元测试。
3. **不写巨无霸文件**：
   - 新增或重构的 `.vue` / `.ts` / `.go` 文件**软上限 350 行、硬上限 550 行**，超限由门禁脚本直接阻断，必须按职责拆分。
4. **严守单一契约与零裸 `fetch()`**：
   - 前后端接口以 `docs/api/openapi.yaml` 为唯一真相源；除 `web/src/api/client.ts` 外，禁止在任何组件或页面手写 `fetch('/api/...')`；禁止手改自动生成的 `web/src/api/schema.ts`。
5. **严守实色精工视觉红线（机审拦截）**：
   - 仅保留亮/暗两套实色主题，**不引入毛玻璃与多套皮肤**；
   - `pages/`、`widgets/` 严禁硬编码 `#hex` 颜色、严禁 `!important`、严禁对停用行使用低 `opacity`（遵循可读停用规则）、严禁在 `.card` 内嵌套带 `1px` 实线边框的子卡片（杜绝卡中卡）。
6. **配置意图与生成产物严格分离**：
   - SQLite（或主配置文件）是唯一用户意图真相源；渲染给 Caddy / ddns-go / Natter 的运行文件全部输出到 `data/gen/`，随时可重建；
   - 任何配置写入必走「临时文件渲染 → 上游校验（如 `caddy validate`）→ 原子替换 → 平滑重载 → 失败回滚」。
7. **替换即退役旧代码，禁止双轨与孤儿模块**：
   - 新方案落地时在同一提交内删除被替代的旧组件、旧样式、旧接口与废弃类型；`npm run guard` 自动扫描入口不可达的孤儿文件（`[ORPHAN-MODULE]`），违规直接阻断。
8. **提交前必过全门禁，且严禁泄露真实家庭网络隐私**：
   - 任何改动在提交前必须通过 `web/` 的 `npm run verify` 与根目录 Go 校验（`go vet ./...`、`go test ./...`）；
   - 仓库所有跟踪文件、测试、文档与原型严禁出现真实内网网段、公网 IP、个人域名、MAC、Token 或本机绝对路径（统一使用 `192.168.1.x` / `198.51.100.x` / `2001:db8::/32` / `example.com`）。

## 仓库目录速览

```text
NetGate/
├── cmd/netgate/            # Go 单二进制入口（含嵌入前端静态资源）
├── internal/               # Go 后端分层模块
│   ├── api/                # HTTP 路由与 OpenAPI 处理器
│   ├── caddy/              # Caddyfile 渲染、validate 校验与热重载
│   ├── ddns/               # ddns-go 配置生成与状态探测
│   ├── tunnel/             # Natter 保活编排与客户端脱敏导出
│   ├── integration/        # 外部联动（ikuai / cloudflare / notify）
│   ├── pipeline/           # 端口变更事务管道（DNAT -> CF -> Webhook -> TG）
│   ├── store/              # SQLite 意图状态存储与版本快照
│   └── updater/            # 上游二进制原子升级与 backup 回滚
├── web/                    # 独立前端工作区（Vue 3.5 + TypeScript + Vite）
│   ├── scripts/            # check-guardrails.mjs / orphan-modules.mjs / vi-guard.mjs / build-manifest.mjs
│   ├── tests/              # Node 原生单元测试与契约检查
│   └── src/
│       ├── theme/          # 亮/暗实色 Token 与基础样式（零业务依赖）
│       ├── widgets/        # 纯 Props 展示组件（零 API 依赖）
│       ├── adapters/       # 纯函数业务适配层（预设/导出/聚合，必配单测）
│       ├── api/            # 唯一 HTTP 客户端（client.ts）与生成的 schema.ts
│       └── pages/          # 6 个页面薄装配层
├── deploy/openrc/          # Alpine OpenRC supervise-daemon 模板（含 GOMEMLIMIT）
├── scripts/                # 全仓校验脚本（verify.ps1 / check-go-guardrails.mjs）
└── docs/                   # 架构、反屎山规章、OpenAPI 契约与离线交互原型
```

## 常用命令

```bash
# 前端（在 web/ 下执行）
npm ci                 # 安装依赖
npm run dev            # 本地开发（代理 /api 至后端）
npm run gen:api        # 从 ../docs/api/openapi.yaml 生成 src/api/schema.ts
npm run guard          # 反屎山 + 视觉 Token + 孤儿模块机审
npm run typecheck      # vue-tsc --noEmit 类型检查
npm run test           # 单元测试 + OpenAPI / ui-manifest 契约检查
npm run build          # 生产构建并生成 ui-manifest.json
npm run verify         # 提交前一键前端全门禁（guard + typecheck + test + build）

# 后端（在仓库根目录执行）
go vet ./...           # 静态检查
go test ./...          # Go 单元测试
pwsh/powershell -File scripts/verify.ps1   # 全仓前后端一键门禁
```
