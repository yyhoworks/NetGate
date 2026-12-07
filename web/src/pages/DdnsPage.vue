<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  getSettings, listDdnsRecords, previewDdnsConfig, saveSettings, syncDdns,
  type ConfigPreview, type DdnsRecord, type SettingsPayload
} from '../api/client'
import { maskDomain, maskFreeText, maskHostPort, maskIpv6, maskUrl } from '../adapters/privacy'
import { copyTextSafely } from '../composables/useClipboard'
import { usePrivacyMode } from '../composables/usePrivacyMode'
import { useToast } from '../composables/useToast'
import SplitActionButton from '../widgets/SplitActionButton.vue'
import DdnsEditModal, { type DdnsModalData, type DdnsModalMode } from '../widgets/DdnsEditModal.vue'
import DdnsTelemetryStrip from '../widgets/DdnsTelemetryStrip.vue'

const router = useRouter()
const { showToast } = useToast()
const { privacyMode } = usePrivacyMode()

const syncedAt = ref('--:--')
const localIpv6 = ref('')
const records = ref<DdnsRecord[]>([])
const preview = ref<ConfigPreview | null>(null)
const settings = ref<SettingsPayload | null>(null)
const saving = ref(false)
const recFilter = ref<'all' | 'ddns-go' | 'natter'>('all')

const modalOpen = ref(false)
const modalMode = ref<DdnsModalMode>('ipv6')
let modalSession = 0

const syncOptions = [
  { id: 'sync', label: '立即写入并同步 ddns-go', description: '重新生成配置并推送到 Cloudflare' },
  { id: 'diff', label: '仅远端对账（只读）', description: '比对本地与 Cloudflare 记录差异，不写入' }
] as const

const ddnsCount = computed(() => records.value.filter((r) => r.source === 'ddns-go').length)
const natterCount = computed(() => records.value.length - ddnsCount.value)
const ddnsAllInSync = computed(() => {
  const list = records.value.filter((r) => r.source === 'ddns-go')
  return list.length > 0 && list.every((r) => r.inSync)
})

const visibleRecords = computed(() => {
  if (recFilter.value === 'all') return records.value
  if (recFilter.value === 'ddns-go') return records.value.filter((r) => r.source === 'ddns-go')
  return records.value.filter((r) => r.source !== 'ddns-go')
})

const modalInitial = computed<DdnsModalData | null>(() => {
  const s = settings.value
  if (!s) return null
  return {
    netInterface: s.netInterface || 'eth0',
    ddnsTtl: s.ddnsTtl || 120,
    ddnsIntervalSec: s.ddnsIntervalSec || 120,
    ddnsIpv6Enabled: Boolean(s.ddnsIpv6Enabled),
    ddnsIpv6Domains: [...(s.ddnsIpv6Domains ?? [])],
    ddnsIpv6GetType: s.ddnsIpv6GetType === 'url' ? 'url' : 'netInterface',
    ddnsIpv6Url: s.ddnsIpv6Url || 'https://6.ipw.cn',
    ddnsIpv6Reg: s.ddnsIpv6Reg || '@1',
    ddnsIpv4Enabled: Boolean(s.ddnsIpv4Enabled),
    ddnsIpv4Domains: [...(s.ddnsIpv4Domains ?? [])],
    ddnsIpv4GetType: s.ddnsIpv4GetType === 'netInterface' ? 'netInterface' : 'url',
    ddnsIpv4Url: s.ddnsIpv4Url || 'https://4.ipw.cn'
  }
})

function formatRecVal(rec: DdnsRecord): string {
  if (!privacyMode.value) return rec.value
  if (rec.recordType === 'AAAA' && rec.value.includes(':')) return maskIpv6(rec.value, true)
  if (/^\d+\.\d+\.\d+\.\d+/.test(rec.value)) return maskHostPort(rec.value, true)
  return rec.value
}

async function load() {
  try {
    const [res, cfg] = await Promise.all([listDdnsRecords(), getSettings()])
    syncedAt.value = res.syncedAt
    localIpv6.value = res.localIpv6
    records.value = res.items
    settings.value = cfg
  } catch (err) {
    showToast(err instanceof Error ? err.message : '加载 DDNS 配置失败')
  }
}

function openEditModal(mode: DdnsModalMode) {
  preview.value = null
  modalSession += 1
  modalMode.value = mode
  modalOpen.value = true
}

async function persistSettings(next: SettingsPayload, msg: string, closeSession?: number) {
  if (saving.value) return
  saving.value = true
  try {
    settings.value = await saveSettings({ ...next, cloudflareToken: '', telegramBotToken: '' })
    if (closeSession !== undefined && closeSession === modalSession) modalOpen.value = false
    await load()
    showToast(msg)
  } catch (err) {
    showToast(err instanceof Error ? err.message : '保存 DDNS 配置失败')
  } finally { saving.value = false }
}

async function onModalSubmit(payload: DdnsModalData) {
  if (!settings.value) return
  const session = modalSession
  await persistSettings({ ...settings.value, ...payload }, 'DDNS 配置已保存，并热写入 ddns-go.yaml', session)
}

async function toggleTask(which: 'ipv6' | 'ipv4') {
  if (!settings.value || saving.value) return
  const nextEnabled = which === 'ipv6' ? !settings.value.ddnsIpv6Enabled : !settings.value.ddnsIpv4Enabled
  await persistSettings({
    ...settings.value,
    ddnsIpv6Enabled: which === 'ipv6' ? nextEnabled : settings.value.ddnsIpv6Enabled,
    ddnsIpv4Enabled: which === 'ipv4' ? nextEnabled : settings.value.ddnsIpv4Enabled
  }, `${which === 'ipv6' ? 'IPv6 (AAAA)' : 'IPv4 (A)'} 同步任务已${nextEnabled ? '启用' : '停用'}`)
}

async function onSync(mode: 'sync' | 'diff') {
  try { const res = await syncDdns(mode); await load(); showToast(res.message) }
  catch (err) { showToast(err instanceof Error ? err.message : '同步失败') }
}

async function openPreview() {
  try { modalOpen.value = false; preview.value = await previewDdnsConfig() }
  catch (err) { showToast(err instanceof Error ? err.message : '加载配置预览失败') }
}

async function copyIpv6() {
  if (!localIpv6.value) return
  const ok = await copyTextSafely(localIpv6.value)
  if (!ok) { showToast('复制失败，请手动选中复制'); return }
  showToast(privacyMode.value ? '已复制公网 IPv6（隐私模式隐藏原文）' : '已复制本机公网 IPv6')
}

onMounted(load)
</script>

<template>
  <div class="ddns-wrap">
    <DdnsTelemetryStrip
      v-if="settings"
      :net-interface="settings.netInterface"
      :local-ipv6-display="maskIpv6(localIpv6 || '未探测到公网 IPv6', privacyMode)"
      :has-ipv6="Boolean(localIpv6)"
      :ipv6-reg="settings.ddnsIpv6Reg || '@1'"
      :synced-at="syncedAt"
      :ddns-ttl="settings.ddnsTtl"
      :ddns-interval-sec="settings.ddnsIntervalSec"
      :cf-token-ready="Boolean(settings.cloudflareTokenConfigured)"
      :ddns-count="ddnsCount"
      :natter-count="natterCount"
      :ddns-all-in-sync="ddnsAllInSync"
      @copy-ipv6="copyIpv6"
      @edit-policy="openEditModal('policy')"
    />

    <!-- Layer 2: Sync Task Summary Card (Overview + Instant Switch + Centered Modal Edit) -->
    <div v-if="settings" class="card">
      <div class="card-hd">
        <h2>DDNS 同步任务（ddns-go · Cloudflare）</h2>
        <span class="layer-pill editable">点击右侧编辑修改</span>
        <div class="sp" />
        <button type="button" class="btn sm subtle" @click="openPreview">查看 ddns-go.yaml</button>
      </div>

      <div class="task-list">
        <div class="tile task-row" :class="{ 'task-off': !settings.ddnsIpv6Enabled }">
          <div class="task-badge mono" :class="settings.ddnsIpv6Enabled ? 'info' : ''">AAAA</div>
          <div class="task-body">
            <div class="task-top">
              <strong class="task-title">IPv6 (AAAA) 同步任务</strong>
              <span class="tag pill" :class="settings.ddnsIpv6Enabled ? 'ok' : ''">
                {{ settings.ddnsIpv6Enabled ? '运行中' : '已停用' }}
              </span>
              <span class="faint mono">
                {{
                  settings.ddnsIpv6GetType === 'netInterface'
                    ? `网卡 ${settings.netInterface} · 规则 ${settings.ddnsIpv6Reg || '@1'}`
                    : `接口 ${maskUrl(settings.ddnsIpv6Url ?? '', privacyMode)}`
                }}
              </span>
            </div>
            <div class="chip-list">
              <span
                v-for="d in settings.ddnsIpv6Domains"
                :key="d"
                class="tag mono"
              >
                {{ maskDomain(d, privacyMode) }}
              </span>
              <span v-if="!settings.ddnsIpv6Domains?.length" class="faint">未配置解析域名</span>
            </div>
          </div>
          <div class="task-acts">
            <button
              type="button"
              class="sw"
              :class="{ on: settings.ddnsIpv6Enabled }"
              :disabled="saving"
              role="switch"
              :aria-checked="settings.ddnsIpv6Enabled"
              aria-label="切换 IPv6 同步任务"
              @click="toggleTask('ipv6')"
            />
            <button type="button" class="btn sm" @click="openEditModal('ipv6')">编辑配置</button>
          </div>
        </div>

        <div class="tile task-row" :class="{ 'task-off': !settings.ddnsIpv4Enabled }">
          <div class="task-badge mono" :class="settings.ddnsIpv4Enabled ? 'ok' : ''">A</div>
          <div class="task-body">
            <div class="task-top">
              <strong class="task-title">IPv4 (A) 同步任务</strong>
              <span class="tag pill" :class="settings.ddnsIpv4Enabled ? 'ok' : ''">
                {{ settings.ddnsIpv4Enabled ? '运行中' : '已停用' }}
              </span>
              <span class="faint">
                {{
                  settings.ddnsIpv4Enabled
                    ? settings.ddnsIpv4GetType === 'netInterface'
                      ? `网卡 ${settings.netInterface}`
                      : `接口 ${maskUrl(settings.ddnsIpv4Url ?? '', privacyMode)}`
                    : 'CGNAT 下建议关闭，A / TXT 记录交由「打洞直通」Natter 维护'
                }}
              </span>
            </div>
            <div class="chip-list">
              <span
                v-for="d in settings.ddnsIpv4Domains"
                :key="d"
                class="tag mono"
              >
                {{ maskDomain(d, privacyMode) }}
              </span>
              <span v-if="!settings.ddnsIpv4Domains?.length" class="faint">当前无 IPv4 直写域名</span>
            </div>
          </div>
          <div class="task-acts">
            <button
              type="button"
              class="sw"
              :class="{ on: settings.ddnsIpv4Enabled }"
              :disabled="saving"
              role="switch"
              :aria-checked="settings.ddnsIpv4Enabled"
              aria-label="切换 IPv4 同步任务"
              @click="toggleTask('ipv4')"
            />
            <button type="button" class="btn sm" @click="openEditModal('ipv4')">编辑配置</button>
          </div>
        </div>
      </div>
    </div>

    <!-- Layer 3: Cloudflare Records Reconciliation -->
    <div class="card">
      <div class="card-hd">
        <h2>Cloudflare 解析记录总览</h2>
        <span class="layer-pill readonly">只读对账</span>
        <div class="seg sm">
          <button type="button" :class="{ on: recFilter === 'all' }" @click="recFilter = 'all'">全部 ({{ records.length }})</button>
          <button type="button" :class="{ on: recFilter === 'ddns-go' }" @click="recFilter = 'ddns-go'">ddns-go ({{ ddnsCount }})</button>
          <button type="button" :class="{ on: recFilter === 'natter' }" @click="recFilter = 'natter'">Natter ({{ natterCount }})</button>
        </div>
        <div class="sp" />
        <span class="faint mono tnum">最近检查 {{ syncedAt }}</span>
        <SplitActionButton
          primary-label="立即同步"
          :options="syncOptions"
          @primary="onSync('sync')"
          @select="(id) => onSync(id === 'diff' ? 'diff' : 'sync')"
        />
      </div>

      <div v-for="rec in visibleRecords" :key="`${rec.recordType}-${rec.host}-${rec.source}`" class="hairline-row">
        <span class="tag rec-badge" :class="rec.recordType === 'AAAA' ? 'info' : 'ok'">{{ rec.recordType }}</span>
        <div class="rec-mid">
          <div class="mono strong-txt trunc">{{ maskDomain(rec.host, privacyMode) }}</div>
          <div class="mono faint tnum trunc">{{ formatRecVal(rec) }}</div>
        </div>
        <button
          v-if="rec.source !== 'ddns-go'"
          type="button"
          class="btn sm subtle mini-btn"
          @click="router.push('/tunnel')"
        >
          打洞直通维护 ↗
        </button>
        <span v-else class="tag">ddns-go</span>
        <span class="tag pill" :class="rec.inSync ? 'ok' : 'warn'">{{ rec.inSync ? '一致' : '待同步' }}</span>
      </div>
    </div>

    <DdnsEditModal
      :open="modalOpen"
      :mode="modalMode"
      :initial="modalInitial"
      :local-ipv6-display="maskIpv6(localIpv6 || '未探测', privacyMode)"
      :saving="saving"
      :privacy-mode="privacyMode"
      @close="modalOpen = false"
      @submit="onModalSubmit"
    />

    <div v-if="preview" class="modal-backdrop" @click.self="preview = null">
      <div class="modal-dialog" role="dialog" aria-modal="true">
        <div class="modal-hd">
          <h3>已生成 ddns-go.yaml（凭据已自动脱敏）</h3>
          <button type="button" class="btn sm subtle" @click="preview = null">关闭</button>
        </div>
        <div class="modal-body">
          <pre class="preview-code mono">{{ maskFreeText(preview.content, privacyMode) }}</pre>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.ddns-wrap,
.task-list { display: flex; flex-direction: column; gap: 14px; }
.mini-btn { height: 24px; padding: 0 9px; font-size: 11.5px; }
.task-row { flex-direction: row; align-items: center; gap: 14px; padding: 14px 16px; }
.task-off .task-title { text-decoration: line-through; color: var(--ink-faint); }
.task-badge {
  width: 40px; height: 40px; border-radius: 11px; background: var(--fill2); color: var(--ink-faint);
  display: grid; place-items: center; font-size: 11.5px; font-weight: 700; flex: none;
}
.task-badge.info { background: var(--info-soft); color: var(--info); }
.task-badge.ok { background: var(--ok-soft); color: var(--ok); }
.task-body { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 6px; }
.task-top, .chip-list { display: flex; align-items: center; gap: 7px; flex-wrap: wrap; font-size: 12px; }
.task-title { font-size: 14px; }
.task-acts { display: flex; align-items: center; gap: 10px; flex: none; }
.rec-badge { min-width: 44px; }
.rec-mid { flex: 1; min-width: 0; }
.strong-txt { font-weight: 600; }
.preview-code {
  margin: 0; background: var(--fill); border-radius: var(--r-tile);
  padding: 14px; overflow: auto; font-size: 12px; line-height: 1.5;
}
@media (max-width: 680px) {
  .task-row { flex-direction: column; align-items: stretch; }
  .task-acts { justify-content: flex-end; }
}
</style>
