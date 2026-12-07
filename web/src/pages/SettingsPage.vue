<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  applyLuckyImport, checkEngineUpdate, clearDemoRules, createBackup, getSettings,
  listBackups, listEngines, previewLuckyImport, restoreBackup, saveSettings,
  testCloudflare, testTelegram,
  type BackupSnapshot, type EngineStatus, type LuckyImportPreview, type SettingsPayload
} from '../api/client'
import { maskDomain, maskFreeText, maskHostPort, maskSecretId, maskUrl } from '../adapters/privacy'
import { usePrivacyMode } from '../composables/usePrivacyMode'
import { useUnsavedGuard } from '../composables/useUnsavedGuard'
import { useToast } from '../composables/useToast'
import LuckyImportPanel, { type LuckyFormPayload } from '../widgets/LuckyImportPanel.vue'

const { showToast } = useToast()
const { privacyMode } = usePrivacyMode()

const activeTab = ref<'creds' | 'notify' | 'lucky' | 'engines' | 'backup'>('creds')
const form = ref<SettingsPayload>({
  zoneName: 'example.com', netInterface: 'eth0', acmeEmail: '',
  certDomains: ['*.example.com', '*.ipv6.example.com', '*.ipv4.example.com'], listenPorts: [443, 6888],
  ikuaiEndpoint: 'http://192.168.1.1', webhookUrl: 'https://hook.example.test/port-sync',
  telegramProxyUrl: 'http://192.168.1.3:7890', telegramChatId: '',
  ddnsIntervalSec: 300, ddnsTtl: 120,
  ddnsIpv6Enabled: true, ddnsIpv6GetType: 'netInterface', ddnsIpv6Url: 'https://6.ipw.cn', ddnsIpv6Reg: '@1',
  ddnsIpv6Domains: ['*.example.com', '*.ipv6.example.com'],
  ddnsIpv4Enabled: false, ddnsIpv4GetType: 'url', ddnsIpv4Url: 'https://4.ipw.cn', ddnsIpv4Domains: [],
  cloudflareTokenConfigured: false, telegramConfigured: false, cloudflareToken: '', telegramBotToken: ''
})
const engines = ref<EngineStatus[]>([])
const backups = ref<BackupSnapshot[]>([])
const backupNote = ref('')
const dirty = ref(false)
const saving = ref(false)
const testingCf = ref(false)
const testingTg = ref(false)

const luckyLoading = ref(false)
const luckyApplying = ref(false)
const luckyPreview = ref<LuckyImportPreview | null>(null)
const maskedLuckyProxies = computed(() => (luckyPreview.value?.proxies ?? []).map((p) => ({ ...p, host: maskDomain(p.host, privacyMode.value), target: maskUrl(p.target, privacyMode.value) })))
const maskedLuckyTunnels = computed(() => (luckyPreview.value?.tunnels ?? []).map((t) => ({ ...t, forwardTarget: maskHostPort(t.forwardTarget, privacyMode.value) })))
const maskedLuckyWarnings = computed(() => (luckyPreview.value?.warnings ?? []).map((w) => maskFreeText(w, privacyMode.value)))

useUnsavedGuard(() => dirty.value)

async function loadAll() {
  try {
    const [cfg, engs, snaps] = await Promise.all([getSettings(), listEngines(), listBackups()])
    form.value = { ...cfg, cloudflareToken: '', telegramBotToken: '' }
    engines.value = engs
    backups.value = snaps
    dirty.value = false
  } catch (err) { showToast(err instanceof Error ? err.message : '加载设置失败') }
}

async function onSave() {
  saving.value = true
  try {
    const saved = await saveSettings(form.value)
    form.value = { ...saved, cloudflareToken: '', telegramBotToken: '' }
    dirty.value = false
    showToast(`设置已保存并热生效（主域名 ${maskDomain(saved.zoneName, privacyMode.value)}）`)
  } catch (err) { showToast(err instanceof Error ? err.message : '保存设置失败') }
  finally { saving.value = false }
}

async function onTestCloudflare() {
  testingCf.value = true
  try { showToast((await testCloudflare()).message) }
  catch (err) { showToast(err instanceof Error ? err.message : 'Cloudflare 连通性测试失败') }
  finally { testingCf.value = false }
}

async function onTestTelegram() {
  testingTg.value = true
  try { showToast((await testTelegram()).message) }
  catch (err) { showToast(err instanceof Error ? err.message : 'Telegram 测试发送失败') }
  finally { testingTg.value = false }
}

async function onClearDemo() {
  if (!window.confirm('确认清空全部反代与打洞规则吗？系统会自动先留存一份当前快照。')) return
  try {
    const res = await clearDemoRules()
    backups.value = await listBackups()
    showToast(res.message)
  } catch (err) { showToast(err instanceof Error ? err.message : '清空失败') }
}

async function onLuckyPreview(payload: LuckyFormPayload) {
  luckyLoading.value = true
  try {
    luckyPreview.value = await previewLuckyImport(payload)
    showToast(`已读取 ${luckyPreview.value.proxies.length} 条反代、${luckyPreview.value.tunnels.length} 条打洞`)
  } catch (err) { showToast(err instanceof Error ? err.message : '读取 Lucky 失败') }
  finally { luckyLoading.value = false }
}

async function onLuckyApply(payload: LuckyFormPayload) {
  if (!window.confirm('确认导入以上 Lucky 规则吗？系统会自动先留存一份当前快照。')) return
  luckyApplying.value = true
  try {
    const res = await applyLuckyImport(payload)
    luckyPreview.value = null
    backups.value = await listBackups()
    showToast(res.message)
  } catch (err) { showToast(err instanceof Error ? err.message : '导入失败') }
  finally { luckyApplying.value = false }
}

async function onCheckEngine(name: EngineStatus['name']) {
  try { showToast((await checkEngineUpdate(name)).message) }
  catch (err) { showToast(err instanceof Error ? err.message : '检查更新失败') }
}

async function onCreateBackup() {
  try {
    const snap = await createBackup(backupNote.value.trim() || '手动快照')
    backupNote.value = ''
    backups.value = await listBackups()
    showToast(`已创建快照 ${snap.id}`)
  } catch (err) { showToast(err instanceof Error ? err.message : '创建快照失败') }
}

async function onRestoreBackup(id: string) {
  if (!window.confirm(`确定回滚到快照 ${id} 吗？系统会自动先留存一份当前快照。`)) return
  try {
    const res = await restoreBackup(id)
    await loadAll()
    showToast(res.message)
  } catch (err) { showToast(err instanceof Error ? err.message : '回滚失败') }
}

function formatKB(bytes: number): string {
  return `${Math.max(1, Math.round(bytes / 1024))} KB`
}

onMounted(loadAll)
</script>

<template>
  <div class="settings-wrap">
    <div class="tabs">
      <button type="button" :class="{ on: activeTab === 'creds' }" @click="activeTab = 'creds'">基础与凭据</button>
      <button type="button" :class="{ on: activeTab === 'notify' }" @click="activeTab = 'notify'">通知渠道</button>
      <button type="button" :class="{ on: activeTab === 'lucky' }" @click="activeTab = 'lucky'">从 Lucky 导入</button>
      <button type="button" :class="{ on: activeTab === 'engines' }" @click="activeTab = 'engines'">引擎升级 ({{ engines.length }})</button>
      <button type="button" :class="{ on: activeTab === 'backup' }" @click="activeTab = 'backup'">备份恢复 ({{ backups.length }})</button>
    </div>

    <div v-if="dirty" class="dirty-bar">
      <span>当前页面有尚未保存的更改（离开前将由 unsavedGuard 拦截确认）</span>
      <div class="dirty-acts">
        <button type="button" class="btn sm subtle" @click="loadAll">放弃更改</button>
        <button type="button" class="btn sm pri" :disabled="saving" @click="onSave">保存并热生效</button>
      </div>
    </div>

    <div v-if="activeTab === 'creds'" class="bento-row">
      <div class="card span-7">
        <div class="card-hd">
          <h2>基础网络与 Cloudflare 凭据</h2>
          <span class="layer-pill editable">可编辑</span>
          <div class="sp" />
          <span class="tag pill" :class="form.cloudflareTokenConfigured ? 'ok' : 'warn'">
            {{ form.cloudflareTokenConfigured ? 'CF Token 已配置' : '待填写 CF Token' }}
          </span>
        </div>

        <div class="two-col">
          <label class="field">
            <span>主域名（Cloudflare Zone）</span>
            <input v-if="privacyMode" :value="maskDomain(form.zoneName ?? '', true)" readonly class="inp mono" />
            <input v-else v-model="form.zoneName" class="inp mono" placeholder="example.com" @input="dirty = true" />
          </label>
          <label class="field">
            <span>IPv6 公网网卡名</span>
            <input v-model="form.netInterface" class="inp mono" placeholder="eth0" @input="dirty = true" />
          </label>
        </div>

        <label class="field">
          <span>Cloudflare API Token（需 Zone:DNS:Edit；留空保持已存值）</span>
          <input
            v-model="form.cloudflareToken"
            type="password"
            class="inp mono"
            :placeholder="form.cloudflareTokenConfigured ? '已安全保存（留空则不修改）' : '输入 40 位 Cloudflare API Token'"
            @input="dirty = true"
          />
        </label>
        <label class="field">
          <span>爱快路由器地址（静态 DNAT 联动）</span>
          <input v-if="privacyMode" :value="maskUrl(form.ikuaiEndpoint ?? '', true)" readonly class="inp mono" />
          <input v-else v-model="form.ikuaiEndpoint" class="inp mono" @input="dirty = true" />
        </label>
        <label class="field">
          <span>跳板机 Webhook 回调（支持 #{ip} / #{port} / #{ipAddr}）</span>
          <input v-if="privacyMode" :value="maskUrl(form.webhookUrl ?? '', true)" readonly class="inp mono" />
          <input v-else v-model="form.webhookUrl" class="inp mono" @input="dirty = true" />
        </label>

        <div class="card-foot">
          <button type="button" class="btn sm ghost" :disabled="testingCf" @click="onTestCloudflare">
            {{ testingCf ? '检测中...' : '测试 Cloudflare 连通性' }}
          </button>
          <button type="button" class="btn sm pri" :disabled="!dirty || saving" @click="onSave">保存并热生效</button>
        </div>
      </div>

      <div class="card span-5">
        <div class="card-hd">
          <h2>凭据安全与热生效说明</h2>
          <span class="layer-pill readonly">只读说明</span>
        </div>
        <div class="tile">
          <strong>密钥零明文回传</strong>
          <span class="faint">所有 API Token 仅以 0600 权限落盘到节点环境变量文件，前端页面绝不回显明文。</span>
        </div>
        <div>
          <div class="hairline-row"><span class="muted">Cloudflare DNS-01 / DDNS</span><span class="tag pill" :class="form.cloudflareTokenConfigured ? 'ok' : 'warn'">{{ form.cloudflareTokenConfigured ? '就绪' : '未配置' }}</span></div>
          <div class="hairline-row"><span class="muted">Telegram Bot 推送</span><span class="tag pill" :class="form.telegramConfigured ? 'ok' : ''">{{ form.telegramConfigured ? '就绪' : '未配置' }}</span></div>
          <div class="hairline-row"><span class="muted">隐私脱敏截图模式</span><span class="tag pill" :class="privacyMode ? 'ok' : 'info'">{{ privacyMode ? '已开启（敏感输入锁定）' : '顶栏一键开关' }}</span></div>
        </div>
      </div>
    </div>

    <div v-else-if="activeTab === 'notify'" class="bento-row">
      <div class="card span-7">
        <div class="card-hd">
          <h2>Telegram 通知渠道</h2>
          <span class="layer-pill editable">可编辑</span>
          <div class="sp" />
          <span class="tag pill" :class="form.telegramConfigured ? 'ok' : ''">
            {{ form.telegramConfigured ? 'Bot Token 已配置' : '未配置 Bot Token' }}
          </span>
        </div>

        <label class="field">
          <span>Telegram Bot Token（留空保持已存值）</span>
          <input
            v-model="form.telegramBotToken"
            type="password"
            class="inp mono"
            :placeholder="form.telegramConfigured ? '已安全保存（留空则不修改）' : '输入 Bot Token'"
            @input="dirty = true"
          />
        </label>
        <div class="two-col">
          <label class="field">
            <span>Telegram Chat ID</span>
            <input v-if="privacyMode" :value="maskSecretId(form.telegramChatId ?? '', true)" readonly class="inp mono" />
            <input v-else v-model="form.telegramChatId" class="inp mono" placeholder="例如 123456789" @input="dirty = true" />
          </label>
          <label class="field">
            <span>HTTP 代理地址（仅通知走代理）</span>
            <input v-if="privacyMode" :value="maskUrl(form.telegramProxyUrl ?? '', true)" readonly class="inp mono" />
            <input v-else v-model="form.telegramProxyUrl" class="inp mono" @input="dirty = true" />
          </label>
        </div>

        <div class="card-foot">
          <button type="button" class="btn sm ghost" :disabled="testingTg" @click="onTestTelegram">
            {{ testingTg ? '发送中...' : '发送测试消息' }}
          </button>
          <button type="button" class="btn sm pri" :disabled="!dirty || saving" @click="onSave">保存设置</button>
        </div>
      </div>

      <div class="card span-5">
        <div class="card-hd">
          <h2>支持的通知模板占位符</h2>
          <span class="layer-pill readonly">参考</span>
        </div>
        <div>
          <div class="hairline-row"><code class="mono">#{ip}</code><span class="muted">最新公网打洞 IP</span></div>
          <div class="hairline-row"><code class="mono">#{port}</code><span class="muted">最新公网打洞端口</span></div>
          <div class="hairline-row"><code class="mono">#{ipAddr}</code><span class="muted">组合格式 ip:port</span></div>
        </div>
      </div>
    </div>

    <LuckyImportPanel
      v-else-if="activeTab === 'lucky'"
      :loading="luckyLoading"
      :applying="luckyApplying"
      :proxies="maskedLuckyProxies"
      :tunnels="maskedLuckyTunnels"
      :warnings="maskedLuckyWarnings"
      :has-preview="luckyPreview !== null"
      :privacy-mode="privacyMode"
      @preview="onLuckyPreview"
      @apply="onLuckyApply"
      @invalidate="luckyPreview = null"
    />

    <div v-else-if="activeTab === 'engines'" class="card">
      <div class="card-hd">
        <h2>上游三内核独立升级（SHA-256 校验 + 失败自动回滚）</h2>
      </div>
      <div v-for="eng in engines" :key="eng.name" class="hairline-row">
        <div>
          <strong>{{ eng.name }}</strong>
          <span class="mono faint ver-gap">{{ eng.version }}</span>
          <span v-if="eng.binaryPath" class="mono faint ver-gap">{{ eng.binaryPath }}</span>
        </div>
        <div class="row-acts">
          <span class="tag pill" :class="eng.running ? 'ok' : 'warn'">{{ eng.running ? '运行中' : '已停机' }}</span>
          <button type="button" class="btn sm ghost" @click="onCheckEngine(eng.name)">检查更新</button>
        </div>
      </div>
    </div>

    <div v-else class="card">
      <div class="card-hd">
        <h2>版本化快照（自动留存最近 20 份）</h2>
        <div class="sp" />
        <input v-model="backupNote" class="inp sm note-inp" placeholder="快照备注（可选）" />
        <button type="button" class="btn sm pri" @click="onCreateBackup">立即打快照</button>
        <button type="button" class="btn sm danger" @click="onClearDemo">清空全部规则</button>
      </div>

      <div v-if="backups.length === 0" class="tile">
        <strong>暂无快照</strong>
        <span class="faint">点击右上角「立即打快照」即可在线热备份 SQLite 与生成配置。</span>
      </div>

      <div v-for="snap in backups" :key="snap.id" class="hairline-row">
        <div class="snap-meta">
          <div class="mono strong-txt">{{ snap.id }}</div>
          <div class="faint">{{ snap.note }} · {{ snap.fileCount }} 个文件 · {{ formatKB(snap.sizeBytes) }}</div>
        </div>
        <button type="button" class="btn sm subtle" @click="onRestoreBackup(snap.id)">回滚</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.settings-wrap { display: flex; flex-direction: column; gap: 16px; }
.dirty-bar { display: flex; align-items: center; justify-content: space-between; gap: 12px; background: var(--warn-soft); color: var(--warn); border-radius: 14px; padding: 10px 14px; font-size: 12.5px; font-weight: 500; }
.two-col { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.dirty-acts, .row-acts { display: flex; align-items: center; gap: 8px; }
.field { display: flex; flex-direction: column; gap: 6px; font-size: 12px; font-weight: 600; color: var(--ink-muted); }
.ver-gap { margin-left: 8px; }
.note-inp { width: 180px; }
.snap-meta { min-width: 0; }
.strong-txt { font-weight: 600; }
@media (max-width: 640px) { .two-col { grid-template-columns: 1fr; } }
</style>
