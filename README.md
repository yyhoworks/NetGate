<p align="center">
  <img src="assets/logo.png" alt="NetGate Logo" width="88" height="88" style="border-radius: 18px;" />
</p>

<h1 align="center">NetGate</h1>

<p align="center">
  轻量、模块化、支持三内核独立升级的家庭网络外网入口控制面<br />
  <strong>Go + Vue 3.5 单二进制 · 实测 8.5–11 MB 常驻内存 · 适配 256MB Alpine / Debian（零 Docker）</strong>
</p>

> [!IMPORTANT]
> **项目已于 2026-12-07 在 `v0.4.0` 归档暂停维护**（当前已改用开源社区方案替代以降低长期自维护成本）。  
> 完整已完成能力快照、未完成待办清单与未来重启指南请查阅：**[归档与待办留档（docs/ARCHIVE.md）](docs/ARCHIVE.md)**。

---

## 一键安装（Alpine Linux & Debian / Ubuntu）

自动识别 `amd64 / arm64` 架构与 `OpenRC / systemd` 服务管理器，下载 Release 二进制并自动校验 `SHA-256`：

**Alpine Linux（以 `root` 执行，如无 `curl` 先运行 `apk add curl ca-certificates`）**：
```sh
curl -fsSL https://raw.githubusercontent.com/yyhoworks/NetGate/main/scripts/install.sh | sh
```

**Debian / Ubuntu**：
```bash
curl -fsSL https://raw.githubusercontent.com/yyhoworks/NetGate/main/scripts/install.sh | sudo sh
```

> **进阶选项**：
> - 连同上游三内核（Caddy Cloudflare 版 + Natter + ddns-go）一并安装并指定域名：
>   ```sh
>   curl -fsSL https://raw.githubusercontent.com/yyhoworks/NetGate/main/scripts/install.sh | sh -s -- --zone example.com --with-engines
>   ```
> - 下载阶段临时走局域网代理（不污染运行环境）：追加 `--proxy http://192.168.1.3:7890`
> - 卸载（默认保留数据）：`curl -fsSL https://raw.githubusercontent.com/yyhoworks/NetGate/main/scripts/install.sh | sh -s -- --uninstall`

## 3 步完成配置（全程浏览器 UI 操作，无需 SSH）

1. **打开 Web 控制台**：安装完成后直接浏览器访问 `http://<节点IP>:8080`。
2. **在「系统设置 → 基础与凭据」填写配置**：直接输入主域名（如 `example.com`）、Cloudflare API Token（40 位 `Zone:DNS:Edit`，只写不回显、`0600` 原子落盘并**免重启热生效**）、IPv6 网卡名与 Telegram 通知。
3. **配置或迁移规则**：
   - 新建用户：在「反向代理」点 **+ 新增反代**（内置 Emby / PVE / NAS / 爱快 / qB 预设），在「打洞直通」点 **+ 新增通道**；
   - **Lucky 老用户**：直接在 **「系统设置 → 从 Lucky 导入」** 填 Lucky 地址与临时 `OpenToken`，先只读预览再一键安全迁入（默认全部导入为停用态，零影响现网，且自动先打回滚快照）。

> 进阶环境变量与三内核启停/路由静态 DNAT 手册请查看：**[安装与配置指南（docs/CONFIGURATION.md）](docs/CONFIGURATION.md)**。

---

## 核心架构（不造轮子，三内核零魔改）

- **反向代理与泛域名 TLS**：编排上游原版 `Caddy v2`（双端口 `:443 / :6888` + Cloudflare DNS-01 自动续期 + 临时管理入口 30 分钟自动回收）
- **STUN NAT1 打洞直通**：编排上游原版 `Natter` 纯保活 + 路由器静态内核 DNAT 直通目标主机（零用户态流量折返），内建幂等端口变动回调管道（Cloudflare A/TXT + Webhook + Telegram 独立代理通知）
- **动态域名同步**：编排上游原版 `ddns-go`（本机全局 IPv6 AAAA）+ STUN 回调（IPv4 A/TXT），统一维护一份 Cloudflare 凭据
- **控制面与前端**：Go (`CGO_ENABLED=0`) 单二进制内嵌 `Vue 3.5 + TypeScript + Vite` 静态前端（纯语义实色 CSS，支持亮/暗双主题，零 Tailwind / 零重型 UI 库）
- **在线热备份与原子替换**：SQLite WAL 在线 `VACUUM INTO` 热备份 + 事务表回滚（自动留存回滚前保护快照）+ 上游二进制 SHA-256 流式校验与原子替换回滚

## 本地体验（Windows / macOS / Linux 沙箱）

```bash
./netgate serve --root ./data --listen 127.0.0.1:8080 --seed-demo
```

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

- **归档说明与未完成留档**：[docs/ARCHIVE.md](docs/ARCHIVE.md)
- **安装与配置手册**：[docs/CONFIGURATION.md](docs/CONFIGURATION.md)
- 配置环境变量模板：[deploy/secrets.env.example](deploy/secrets.env.example)
- 开发与 AI 协作总纲：[AGENTS.md](AGENTS.md)
- 视觉规范与 Token 体系：[DESIGN.md](DESIGN.md)
- 分层架构与 Alpine 运行态：[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
- 反屎山工程红线与门禁：[docs/ENGINEERING-RULES.md](docs/ENGINEERING-RULES.md)
- OpenAPI 单一契约：[docs/api/openapi.yaml](docs/api/openapi.yaml)
- 离线交互原型：[docs/ui-prototype.html](docs/ui-prototype.html)
- 更新日志：[CHANGELOG.md](CHANGELOG.md)

## 开源许可

本项目采用 [MIT License](LICENSE) 开源。
