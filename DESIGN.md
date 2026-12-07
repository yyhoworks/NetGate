---
name: NetGate Control Plane
description: Crisp, high-clarity solid Light & Dark control plane for home network reverse proxy, STUN tunneling, DDNS, and wildcard TLS.
colors:
  light-canvas: "#f5f5f7"
  light-card: "#ffffff"
  light-fill: "#f2f2f7"
  light-fill-hover: "#e6e7ee"
  light-line: "rgba(0, 0, 0, 0.085)"
  light-ink: "#1d1d1f"
  light-muted: "#515157"
  light-faint: "#6e6e73"
  primary-blue: "#0071e3"
  system-green-switch: "#249642"
  ok-green: "#1f873a"
  warn-amber: "#b25000"
  bad-red: "#d70015"
  dark-canvas: "#0c0c0e"
  dark-card: "#1c1c1e"
  dark-fill: "#26262a"
  dark-fill-hover: "#323238"
  dark-ink: "#f5f5f7"
  dark-primary: "#0a84ff"
rounded:
  tag: "6px"
  ctl: "10px"
  tile: "12px"
  card: "18px"
  modal: "22px"
  pill: "999px"
controls:
  standard-height: "36px"
  compact-height: "30px"
  sidebar-expanded: "208px"
  sidebar-compact: "72px"
  content-max-std: "1280px"
  content-max-wide: "1480px"
  form-narrow-max: "520px"
---

# Design System: NetGate Control Plane

## 1. 设计北极星：实色精工操控台（Solid Precision Instrument）

NetGate 追求**高可读、低噪点、零装饰浮华**的运维控制台体验：
- **双实色克制配色**：仅维护 `light`（浅灰画布 `#F5F5F7` + 纯白卡片 `#FFFFFF`）与 `dark`（深空黑 `#0C0C0E` + `#1C1C1E` 卡片），**明确不做毛玻璃、不做多套换肤皮肤**，把视觉重心留给实时公网端口、证书剩余天数、DDNS 状态与一键操作。
- **高对比侧栏激活态**：左侧导航保留高辨识度纯黑/纯白反色激活胶囊（`--nav-active-bg` / `--nav-active-ink`），不靠花哨渐变抢戏。
- **信息架构锁死 6 项一级导航**：
  - 概览：`仪表盘`
  - 核心服务：`反向代理`、`打洞直通`、`动态域名`、`证书管理`
  - 维护：`系统设置`
  - 复杂子页面（如系统设置中的凭据/通知/引擎/备份）统一用页内二级胶囊 Tab（`.tabs`）承接，不扩充侧栏数量。

## 2. 颜色与表面层级纪律（机审强制）

| 层级 | 语义用途 | 浅色取值 | 暗色取值 | 约束红线 |
| :--- | :--- | :--- | :--- | :--- |
| **L0 · 画布** | `body` 页面背景 | `--bg` (`#f5f5f7`) | `--bg` (`#0c0c0e`) | 占视口中性基底 |
| **L1 · 主卡片** | `.card`、`.side`、`.topbar`、`.modal` | `--card` (`#ffffff`) | `--card` (`#1c1c1e`) | `1px solid var(--line)` + 轻环境阴影 |
| **L2 · 内嵌块与输入** | `.tile`、`.inp`、`.sel`、`.code-box` | `--fill` (`#f2f2f7`) | `--fill` (`#26262a`) | **禁止在 `.card` 内给 `.tile` 再画 `1px` 实线边框（杜绝卡中卡）** |
| **L3 · 交互态与轨道** | `.tile:hover`、`.tabs` / `.seg` 轨道 | `--fill2` (`#e6e7ee`) | `--fill2` (`#323238`) | 与 `--fill` 保持清晰色阶差 |

### 五条不可违背的视觉规则

1. **语义 Token 铁律**：`pages/` 与 `widgets/` 的 `<style>` 中严禁硬编码 `#hex` / `rgb()` 颜色与 `!important`，全部消费 `src/theme/tokens.css` 语义变量（由 `npm run guard` 自动机审）。
2. **禁止「卡中卡」双边框**：卡片内部的小块（公网通道、临时放行、常驻反代项）一律用 `--fill` 色阶块（`.tile`），列表（DDNS、日志、引擎）一律用透明底 + `1px solid var(--line)` 细分割线。
3. **可读停用规则（禁止 `opacity: 0.5`）**：已停用的反代规则、打洞通道严禁通过整行降 `opacity` 区分；统一使用中性 `--fill` 浅底 + 弱化文字与删除线（`.rule-title`）+ 明确 `已停用` 胶囊标签，保证暗色下依然满足 WCAG AA 对比度。
4. **双档控件高度 + 统一圆角家族**：
   - 标准高度 `36px`（`--ctl-h`）：独立表单输入框、主操作按钮；
   - 紧凑高度 `30px`（`--ctl-h-sm`）：顶栏操作、卡片标题栏按钮、行内操作、表格筛选；**同一行内兄弟控件必须同档高度**；
   - 按钮、开关、分段控件、次级 Tab、徽章全部统一胶囊圆角（`999px`），**严禁混用下划线 Tab（`border-bottom` 指示条）**。
5. **等宽数字与零重排动效**：
   - 端口号、剩余天数、30 分钟倒计时、内存占用、同步耗时全部启用 `font-variant-numeric: tabular-nums`，避免轮询刷新抖动；
   - 进度条与内存条统一使用 `transform: scaleX(...)`，禁止轮询修改 `width` 触发回流。

## 3. 排版与响应式网格

- **空间步进**：严格遵循 `4px` 基准（`4 / 8 / 12 / 16 / 20 / 24px`），卡片间距 `16px`，卡片内边距 `16px 20px`。
- **等高 12 栏 Bento 布局**：仪表盘每一行使用独立 12 栏网格（`align-items: stretch`），同排左右卡片底边严格齐平：
  - 第 1 行：4 个 KPI 卡（`span-3` × 4）；
  - 第 2 行：实时公网通道（`span-8`） + TLS 证书与三内核状态（`span-4`）；
  - 第 3 行：常用入口快捷控制（`span-7`，上 4 路临时放行 + 下 6 路常驻开关） + 动态域名同步（`span-5`）；
  - 第 4 行：近期同步流水（`span-12`）。
- **宽屏收敛与窄表单锁宽**：
  - 内容区最大宽度默认 `1280px`（支持切至 `1480px`），水平居中，避免 2K/4K 屏过度拉伸或大块失衡留白；
  - 单列设置表单固定 `.form-narrow`（`max-width: 520px`），说明文案限制 `max-width: 72ch`。
- **响应式断点**：
  - `> 1180px`：完整双列 Bento + 左侧栏（`208px` 展开 / `72px` 图标折叠态）；
  - `<= 1180px`：主行卡片自动折叠为单列（KPI 保持 2×2）；
  - `<= 900px`：侧栏收为移动端抽屉，顶栏展示菜单按钮。

## 4. 关键运维交互模式

- **服务预设模板（`servicePresets`）**：新增反代抽屉内置常用家庭服务预设（`Emby` / `PVE` / `群晖 NAS` / `爱快` / `qBittorrent` / `Audiobookshell` / `MoviePilot` / `自定义`），一键注入 WebSocket / 跳过自签 TLS / 缓冲头配置。
- **客户端连接导出弹窗（`ClientExportModal`）**：公网通道一键导出带当前实时 STUN 端口的 WireGuard `.conf` / Shadowsocks URI / HTTPS 入口 + 二维码，**安全红线：绝不导出服务端私钥**。
- **分裂主按钮（`SplitActionButton`）**：把低频高危动作收纳到下拉（如 `立即续期 ▾ 强制重签`、`立即同步 ▾ 仅对比一致性`）。
- **未保存离开拦截（`useUnsavedGuard`）**：系统设置页存在未保存修改时，切换路由或关闭页面触发确认拦截。
