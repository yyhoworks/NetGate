# NetGate 系统架构与模块接缝规范

本文档定义 NetGate 的前后端分层架构、依赖方向、4 条核心接缝及 Alpine 256MB 运行态部署模型。**所有新增功能与重构必须先服从本文档边界，再写实现。**

---

## 1. 核心设计哲学：薄控制面 + 深模块 + 明确接缝

NetGate 控制面只做编排，不吞噬数据面：
1. **三内核零魔改**：`Caddy v2`（反代 + ACME）、`Natter`（STUN NAT1 保活）、`ddns-go`（IPv6 AAAA 同步）全部采用上游官方静态二进制，支持独立原子升级。
2. **深模块（Deep Module）**：对外暴露极简接口，把校验、渲染、原子替换、回滚与脱敏导出藏在模块内部；拒绝无意义的薄透传封装。
3. **只为真实变化建接缝**：在「视觉 Token」「前后端 OpenAPI 契约」「上游引擎渲染」「路由器/DNS 外部集成」4 处建立稳定接缝。

---

## 2. 前端五层单向依赖架构（`web/src/`）

```text
               ┌──────────────────────────────────────┐
               │   pages/  （6 个页面薄装配与路由）     │
               └──────────┬──────────┬──────────┬─────┘
                          │          │          │
                          ▼          ▼          ▼
             ┌────────────────┐ ┌─────────┐ ┌────────────────┐
             │   adapters/    │ │widgets/ │ │  composables/  │
             │(预设/导出/聚合) │ │(纯视图) │ │ (状态/离开拦截) │
             └───────┬────────┘ └────┬────┘ └───────┬────────┘
                     │               │              │
                     ▼               │              ▼
             ┌────────────────┐      │      ┌────────────────┐
             │     api/       │      │      │     theme/     │
             │ (OpenAPI 契约) │      │      │ (亮/暗实色Token)│
             └────────────────┘      ▼      └────────────────┘
                               (仅依赖 theme / Props)
```

### 严格依赖矩阵（由 `web/scripts/check-guardrails.mjs` 自动机审）

| 目录 | 职责定位 | 允许依赖 | **严格禁止** |
| :--- | :--- | :--- | :--- |
| `src/theme/` | 亮/暗实色 CSS Token、基础控件与主题切换 | Vue、`@lucide/vue` | **禁止导入** `api/`、`composables/`、`adapters/`、`pages/` |
| `src/widgets/` | 纯 Props 可视化与通用组件（通道卡、证书卡、分裂按钮、导出弹窗等） | Vue、`@lucide/vue`、`src/theme/`、`qrcode` | **禁止导入** `api/`、`composables/`、`adapters/`、`pages/`；禁止发起网络请求 |
| `src/api/` | 唯一 HTTP 客户端（`client.ts`）与 OpenAPI 生成类型（`schema.ts`） | `openapi-fetch` | 禁止手改 `schema.ts`（必须通过 `npm run gen:api` 生成） |
| `src/composables/` | 轮询状态、主题偏好、`useUnsavedGuard` 未保存拦截 | `src/api/`、Vue、纯工具 | 禁止直接操作业务 DOM 样式 |
| `src/adapters/` | **纯函数深模块**：服务预设编译器、WG/SS 脱敏导出器、端口/倒计时/概览状态聚合 | 纯 TypeScript、类型 | 必须纯函数优先，且**每个模块必须有对应的 `web/tests/*.test.mjs` 单元测试** |
| `src/pages/` | 页面装配层：从 `composables/` / `adapters/` 取数喂给 `widgets/` | 除其他 `pages/` 外的任意层 | 禁止裸 `fetch()`；禁止堆砌 >150 行纯数据转换逻辑 |

---

## 3. 后端分层与数据分离（Go）

```text
cmd/netgate/          -> 进程入口、Flag 解析、嵌入 web/dist 静态资源
internal/
├── api/              -> REST API（严格对齐 docs/api/openapi.yaml）与 ui-manifest 校验
├── store/            -> SQLite 唯一意图配置真相源 + backup/ 版本化快照
├── caddy/            -> 从 store 渲染 data/gen/Caddyfile -> caddy validate -> 原子替换 -> HUP/API 重载
├── ddns/             -> 从 store 渲染 data/gen/ddns-go.yaml -> 平滑重载 + 状态巡检
├── tunnel/           -> Natter 进程参数编排、STUN 回调接收、WG/SS 脱敏导出（绝不触碰私钥）
├── integration/      -> 外部适配器（ikuai DNAT / cloudflare DNS / telegram & webhook 通知）
├── pipeline/         -> 端口变更幂等事务管道（去重 -> 爱快 DNAT -> CF A/TXT -> Webhook -> TG）
└── updater/          -> 上游二进制原子替换（下载校验 -> backup 快照 -> 替换 -> 验活失败回滚）
```

### 意图与产物严格隔离红线
- **唯一真相源**：用户规则、预设参数、开关与临时放行到期时间全部存在 `data/netgate.db`（SQLite WAL 模式）；
- **生成产物区**：`data/gen/` 存放渲染生成的 `Caddyfile`、`ddns-go.yaml` 与回调配置，随时可删可由 `store` 重建，**严禁把业务元数据塞进生成文件注释里反解析**；
- **零失败残留**：写入一律采用「临时文件 → 上游 `validate` → `rename` 原子替换 → 重载 → 失败还原旧文件」。

---

## 4. 四条核心接缝（Seams）

1. **接缝 1：视觉 Token 接缝（`web/src/theme/tokens.css`）**：组件只消费语义变量，保证亮/暗实色无缝一致。
2. **接缝 2：单仓 OpenAPI 契约接缝（`docs/api/openapi.yaml`）**：后端改接口必先改 OpenAPI，再跑 `npm run gen:api` 与 `npm run verify`，并通过 `ui-manifest.json` 校验 `api_level`。
3. **接缝 3：上游引擎进程接缝（OpenRC `supervise-daemon`）**：NetGate 不手写重型看门狗，统一复用 Alpine OpenRC `supervise-daemon` 自动拉起与 `HUP` 平滑重载。
4. **接缝 4：外部网络联动接缝（`internal/integration/*`）**：爱快、Cloudflare、Telegram/Webhook 各自通过窄接口隔离，支持单测 Mock，便于未来扩展其他路由器或 DNS 服务商。

---

## 5. Alpine 256MB 运行态部署规范

```text
/opt/netgate/
├── bin/          # netgate、caddy、natter.py、ddns-go
├── data/
│   ├── netgate.db
│   ├── caddy/    # ACME 证书持久化目录
│   └── gen/      # 自动生成的 Caddyfile、ddns-go.yaml（只写不手改）
├── etc/          # secrets.env（0600 权限，仅存凭据）
├── backup/       # 版本化时间戳快照（升级或重大变更前自动落盘）
└── run/          # 运行态状态与 PID/Socket
```

### 内存安全红线（217–256MB VM 防 OOM）
所有 Go 服务的 OpenRC 脚本必须显式配置 `GOMEMLIMIT` 与 `GOGC`：
- `netgate`：`GOGC=40`、`GOMEMLIMIT=32MiB`
- `caddy`：`GOGC=50`、`GOMEMLIMIT=64MiB`
- `ddns-go`：`GOGC=30`、`GOMEMLIMIT=24MiB`
- 全量服务使用 `supervisor=supervise-daemon`、`respawn_delay=2`、`respawn_max=0`。
