# NetGate 反屎山工程规章制度

本规章用于确保 NetGate 在长期迭代中始终保持轻量、清晰、可测、低维护成本。**所有开发者与 AI 助手在改动代码前必须遵守以下红线与门禁。**

---

## 一、十条开发红线（触碰即驳回）

1. **铁律：优先复用成熟开源组件，拒绝重复造轮子**
   - 后端数据面严格复用原版 `Caddy v2`、`Natter`、`ddns-go`，进程托管复用 Alpine OpenRC `supervise-daemon`；
   - 前端已有依赖必须优先复用：`@lucide/vue`（图标）、`openapi-fetch` + `openapi-typescript`（强类型 API 客户端）、`qrcode`（客户端导出二维码），按需引入 `@tanstack/vue-table`；
   - 禁止引入 Tailwind、Ant Design、Element Plus 等重型 UI 框架破坏纯语义 CSS 轻量化体量。
2. **禁止巨无霸文件**
   - 新增或重构的单个 `.vue` / `.ts` / `.go` 文件**软上限 350 行，硬上限 550 行**（自动生成文件 `src/api/schema.ts` 除外）；超限必须按职责拆分为 `widget` + `adapter` 或独立 Go 子模块。
3. **禁止视觉层与纯组件层反向依赖业务层**
   - `web/src/theme/` 与 `web/src/widgets/` 绝对禁止导入 `src/api/`、`src/composables/`、`src/adapters/`、`src/pages/`。
4. **禁止绕过 OpenAPI 客户端**
   - 除 `web/src/api/client.ts` 外，禁止在任何页面或组件里手写裸 `fetch('/api/...')`；
   - 禁止手工修改 `web/src/api/schema.ts`，接口变动一律先更新 `docs/api/openapi.yaml`，再运行 `npm run gen:api`。
5. **禁止业务层样式污染与视觉退化（由 `vi-guard.mjs` 机审）**
   - `web/src/pages/` 与 `web/src/widgets/` 的 `<style>` 中严禁硬编码 `#hex` / `rgb()` 颜色、严禁 `!important`、严禁对停用行写 `opacity: 0.1–0.6`、严禁给卡片内部 `.tile` / 列表行写 `background: var(--card)` 叠加 `1px solid` 形成「卡中卡」。
6. **禁止页面混杂复杂数据转换与多个重弹窗**
   - 服务预设编译、客户端导出拼装、端口/状态聚合等纯逻辑一律下沉至 `web/src/adapters/`，页面只负责装配与交互绑定。
7. **禁止无测试的纯逻辑模块**
   - `web/src/adapters/` 下的每一个 `.ts` 模块**必须配齐 `web/tests/*.test.mjs` 单元测试**（覆盖正常流 + 边界/错误流），缺少对应单测由 `npm run guard` 直接阻断。
8. **禁止前端写死部署根路径**
   - Vite `base` 固定 `./`，路由固定 `createWebHashHistory()`，保证直接挂载在 `/` 或反向代理子路径下均可正常加载。
9. **禁止敏感数据泄露与客户端导出私钥**
   - 严禁提交真实内网网段、公网 IP、个人域名、MAC、Token、API Key、私钥、`dist/`、`node_modules/` 或临时调试垃圾；
   - `ClientExportModal` 及后端导出接口**永远不得包含服务端或客户端真实私钥**。
10. **禁止跳过门禁直接提交，禁止双轨死代码残留**
    - 替换、改版或重构功能时，在同一提交内删除被取代的旧文件、旧样式、旧类型与旧单测；
    - `npm run guard` 自动运行孤儿模块追踪（`[ORPHAN-MODULE]`），入口不可达的残留源码直接拦截。

---

## 二、提交前必跑门禁

### 前端门禁（`web/` 目录）
```bash
npm run guard      # 1. 反屎山 + 视觉 Token + 孤儿模块机审
npm run typecheck  # 2. vue-tsc --noEmit 全量类型检查（0 错误）
npm run test       # 3. Node 单元测试与 OpenAPI / ui-manifest 契约检查
npm run build      # 4. Vite 生产构建与 ui-manifest.json 生成
```
快捷一键命令：`npm run verify`（任意一项失败立即阻断）。

### 后端与全仓门禁（仓库根目录）
```bash
go vet ./...
go test ./...
node scripts/check-go-guardrails.mjs
```
快捷一键命令：`powershell -File scripts/verify.ps1`。

---

## 三、开发节奏与防债阈值

### 1. 小步提交，一件事一个 Commit
- 使用 Conventional Commits：`feat(proxy): ...`、`fix(tunnel): ...`、`refactor(ui): ...`、`docs: ...`、`chore(deploy): ...`；
- 纯重构与新功能分开提交，保证 `git diff` 随时可读。

### 2. 何时必须停下来重构
出现以下任意一条信号时，**暂停加新功能，先做一次小重构再继续**：
- 同一数据格式化/校验逻辑在第 3 个文件里重复出现；
- 为了修一个样式错位，被迫想写 `!important`；
- 单个 `.vue` 或 `.go` 文件接近 450 行且混杂 2 个以上独立职责；
- 某个 `internal/` 包为了完成单一动作需要跨 4 个以上包互相回调。

### 3. 页面交付自检清单（Definition of Done）
每个页面或功能完成前必须逐项确认：
- [ ] **亮色与暗色实色模式**文字与控件对比度清晰，停用态可读无发灰；
- [ ] **桌面宽屏（`1280px` / `1480px`）、折叠侧栏（`72px`）与窄屏（`<= 900px`）**均无错位或拉伸失衡；
- [ ] **空状态 / 加载失败 / 边界输入 / 未保存离开拦截**均有明确反馈；
- [ ] `npm run verify` 与 Go 端门禁 100% 通过。
