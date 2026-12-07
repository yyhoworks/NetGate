# NetGate 项目归档与未完成内容留档

> **归档状态**：已暂停维护（Archived / On Hold）  
> **归档日期**：2026-12-07  
> **定格版本**：`v0.4.0`（commit `ac5a018`）

---

## 1. 归档原因

NetGate 已完成核心控制面与 WebUI 闭环（`v0.4.0`），并在低配 Alpine Linux（`1 vCPU / 256MB RAM`）上验证了约 `11 MB RSS` 的运行表现与零折返打洞链路。

经过评估，目前社区已有开源、明文 JSON 配置、支持在线按需裁剪模块且覆盖面更广的同类项目（如 [Gately](https://gately.cn/)），可直接覆盖家庭网络日常所需的反向代理、ACME 证书、DDNS、STUN 穿透、通知与轻量防护，并显著降低长期自研维护成本。因此决定**暂时停止启动与迭代 NetGate，定格归档于 `v0.4.0`**，保留完整架构资产与未完成清单，后续如需重启可零成本恢复。

---

## 2. 已完成能力快照（`v0.4.0`）

- **Go 单二进制控制面（`CGO_ENABLED=0`）**：
  - SQLite WAL 意图存储与 `data/gen/` 生成产物严格分离；
  - `Caddyfile` 原子渲染、`caddy validate` 校验、双端口 `:443 / :6888`、多域名/LAN-Only 访问控制、管理入口 30 分钟自动回收、x509 PEM 证书状态解析；
  - `ddns-go.yaml` 原子渲染（IPv6 `AAAA` / IPv4 `A` 策略与本地网卡探测）；
  - STUN 端口变动幂等管道（Cloudflare `A` / `TXT` 同步 + Lucky 兼容占位符 Webhook + 独立代理 Telegram 通知）；
  - SQLite `VACUUM INTO` 在线热备份与回滚保护快照、WebUI 凭据 `0600` 原子落盘与免重启热生效；
  - Lucky `OpenToken` 只读预览与一键安全导入（默认停用态、先备份再写入）；
  - Alpine OpenRC / Debian systemd 一键安装脚本（`scripts/install.sh`）与 `GOMEMLIMIT` 调优模板。
- **嵌入式 Vue 3.5 + TypeScript WebUI（`web/`）**：
  - 6 个完整页面（概览、反向代理、打洞直通、DDNS、证书、系统设置），亮/暗双实色主题，统一居中紧凑弹窗；
  - 顶栏全局一键隐私脱敏开关（覆盖域名、IPv6、端口、内网目标、URL/参数、日志、预览与 Toast，隐私态隐藏二维码并锁定敏感编辑）；
  - 客户端 WireGuard / Shadowsocks 脱敏导出与二维码、HTTP 局域网剪贴板降级复制；
  - 全仓反屎山门禁（五层单向依赖、样式 Token 校验、孤儿模块扫描、OpenAPI 强类型生成与单测）100% 通过。

---

## 3. 未完成内容与后续待办留档

如未来决定重启本仓库，按优先级从以下清单继续推进：

### P0 · 生产上线与核心闭环（尚未落地）

1. **生产环境正式切换与长跑验证**
   - 尚未执行从旧网关到 NetGate 的正式切换窗口（调整主路由静态 DNAT 与 IPv6 防火墙白名单指向入口机、拉起 `caddy` / `ddns-go` / `natter-*` 并开启 `NETGATE_RELOAD_CADDY=true`）；
   - 尚未完成跨周长跑验收（ACME 自动续期、CGNAT 断网重拨后打洞自愈、256MB 内存长期水位观察）。
2. **Natter 多实例生命周期自动编排**
   - WebUI 已支持动态新增/编辑/删除 STUN 通道，但底层尚需补齐「自动生成/更新/启停对应 OpenRC `natter-*` 或 systemd `natter@` 服务实例」的进程编排闭环，当前仍需人工预置服务单元。
3. **WebUI 登录鉴权界面**
   - 后端已预留 `NETGATE_ADMIN_TOKEN` / `NETGATE_HOOK_TOKEN` 校验机制，但前端尚未实现登录弹窗、Token 本地安全存储与 401 跳转流程（目前默认仅建议在受信任局域网内监听使用）。

### P1 · 外部联动与运维增强

4. **路由器集成适配器（`internal/integration/` 接缝）**
   - 架构已预留路由器窄接口接缝，尚未落地具体实现；
   - 预留需求：按设备 MAC 从主路由实时读取内网设备公网 IPv6 地址并自动同步 Cloudflare `AAAA` 记录（避免在路由器或各内网设备分散部署 DDNS），以及按需管理静态 DNAT 规则。
5. **上游三内核 WebUI 在线升级闭环**
   - `internal/updater/engines.go` 已实现 SHA-256 校验与原子替换回滚能力，尚未补齐前端一键检测上游最新版、带可选代理下载并触发平滑重启的端到端真机验收。
6. **Cloudflare Redirect / Origin Rules 自动同步**
   - 当前 STUN 回调负责更新 Cloudflare `A` / `TXT` 记录与外部跳板机 Webhook；尚未直连 Cloudflare Ruleset API 自动改写无端口访问重定向规则。
7. **配置明文导出与跨机迁移**
   - 当前快照基于 SQLite `.db` 文件，尚未提供脱敏 JSON/YAML 一键导出与导入恢复功能。

### P2 · 可选功能扩展

8. **轻量安全防护与前置认证**
   - 当前仅提供单规则 `LAN Only (403)` 与管理入口 30 分钟临时放行；如需 IP 黑白名单、频率限制或前置登录认证，建议优先复用 Caddy 原生指令或插件，避免重造轮子。
9. **多 DNS 服务商扩展**
   - 当前 Cloudflare v4 API 为唯一内置提供商，尚未抽象扩展至阿里云 DNS / 腾讯云 DNSPod 等其他服务商。
10. **辅助工具模块**
    - 轻量定时任务（Cron）与局域网网络唤醒（WOL）等周边运维能力（未立项）。

---

## 4. 未来重启指南

1. **先读规范入口**：[AGENTS.md](../AGENTS.md)、[DESIGN.md](../DESIGN.md)、[docs/ARCHITECTURE.md](ARCHITECTURE.md)、[docs/ENGINEERING-RULES.md](ENGINEERING-RULES.md)。
2. **恢复本地开发环境并跑通全仓门禁**：
   ```bash
   # 前端门禁（guard + typecheck + test + build）
   cd web && npm ci && npm run verify

   # 后端校验与单测
   go vet ./... && go test ./...

   # Windows 一键全仓验证（含 Linux amd64 交叉编译）
   powershell -File scripts/verify.ps1
   ```
3. **优先切入点**：先验证 `v0.4.0` 能否在目标节点完整拉起三内核并跑通 7 天长跑（P0-1），再补齐 Natter 进程自动托管（P0-2）与登录鉴权界面（P0-3）。
