# NetGate 技术选型与三内核整合说明

## 1. 设计目标与硬件约束

- 目标运行环境：`1 vCPU / 256MB RAM / 2GB Disk` Alpine Linux（无 Docker、无常驻 Node.js）
- 总常驻内存预算：`<= 90MB`（Go 服务全部通过 OpenRC 显式配置 `GOMEMLIMIT` 与 `GOGC`）
- 升级策略：控制面与三大数据面引擎（`Caddy`、`Natter`、`ddns-go`）完全解耦，任何组件可单独回滚或原子升级。

## 2. 技术栈拍板清单

| 模块 | 选型 | 选型理由 |
| :--- | :--- | :--- |
| 后端控制面 | Go (`CGO_ENABLED=0`) | 单一静态二进制、低内存、原生并发、可 `//go:embed` 前端 |
| 前端框架 | Vue 3.5 + TypeScript + Vite | `<style scoped>` 适配纯语义 CSS、表单/轮询样板少、产物体积极小 |
| 接口契约 | OpenAPI 3.1 + `openapi-typescript` + `openapi-fetch` | 单仓强类型、杜绝手写裸 `fetch` 与字段漂移 |
| 轻量前端库 | `@lucide/vue`、`qrcode` | MIT 许可、零重型 UI 框架包袱 |
| 存储层 | SQLite (WAL) + `data/gen/` | 单一意图真相源与生成配置严格分离，随时可重建 |
| 进程托管 | Alpine OpenRC `supervise-daemon` | 系统级自动拉起 + `HUP` 平滑重载，避免手写看门狗 |
| 反向代理与 TLS | 上游原版 `Caddy v2` (`dns.providers.cloudflare`) | 双端口 `:443 / :6888`、自动 ACME DNS-01、热重载前可 `caddy validate` |
| NAT1 打洞 | 上游原版 `Natter` + 路由器内核 DNAT | 仅做保活与端口变更回调，数据流量由路由器内核直达目标主机 |
| 动态域名 | 上游原版 `ddns-go` + Natter Hook | `ddns-go` 专管本机公网 IPv6 AAAA；Natter Hook 专管 IPv4 A/TXT |

## 3. 关键工作流

1. **反向代理原子生效**：SQLite 写意图 → 渲染 `data/gen/Caddyfile.tmp` → `caddy validate` → 原子替换 `data/gen/Caddyfile` → 平滑重载（失败自动回滚）。
2. **管理入口 30 分钟临时放行**：写入到期时间戳并重载 Caddy，后台定时任务到点自动撤回规则，防止遗忘暴露管理面。
3. **STUN 端口变更事务管道**：幂等去重 → 更新路由器 DNAT → 更新 Cloudflare A/TXT → 触发跳板机 Webhook → 发送 Telegram 通知。
4. **客户端连接安全导出**：实时拼装当前公网 Endpoint 生成 WireGuard `.conf` / Shadowsocks URI + 二维码，严禁包含任何服务端私钥。
