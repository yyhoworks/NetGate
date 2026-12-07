<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  createProxy, fetchOverview, renewCert, syncDdns, tempOpenProxy, updateProxy, updateTunnel,
  type OverviewData
} from '../api/client'
import { buildClientExportSnippet } from '../adapters/clientExport'
import { SERVICE_PRESETS } from '../adapters/servicePresets'
import { certScaleRatio, countActiveProxies, formatCountdown } from '../adapters/formatters'
import { maskDomain, maskFreeText, maskHostPort, maskIpv6 } from '../adapters/privacy'
import { copyTextSafely } from '../composables/useClipboard'
import { usePrivacyMode } from '../composables/usePrivacyMode'
import { useToast } from '../composables/useToast'
import KpiStrip, { type KpiCardItem } from '../widgets/KpiStrip.vue'
import TunnelCards, { type TunnelCardItem } from '../widgets/TunnelCards.vue'
import CertEngineCard from '../widgets/CertEngineCard.vue'
import QuickControlCard from '../widgets/QuickControlCard.vue'
import DdnsSummaryCard, { type DdnsSummaryRow } from '../widgets/DdnsSummaryCard.vue'
import ClientExportModal from '../widgets/ClientExportModal.vue'
import ProxyModal, { type ProxyModalSubmit } from '../widgets/ProxyModal.vue'

const router = useRouter()
const { showToast } = useToast()
const { privacyMode } = usePrivacyMode()

const data = ref<OverviewData | null>(null)
const modalOpen = ref(false)
const exportOpen = ref(false)
const exportTitle = ref('导出客户端连接配置')
const exportSnippet = ref('')
const ddnsExpanded = ref(false)
const logFilter = ref<string>('ALL')

const activeProxyCount = computed(() => (data.value ? countActiveProxies(data.value.proxies) : 0))
const natterRunning = computed(() =>
  Boolean(data.value?.engines.find((e) => e.name === 'natter')?.running)
)

const kpiItems = computed<KpiCardItem[]>(() => {
  if (!data.value) return []
  const activeTunnel = data.value.tunnels.filter((t) => t.enabled).length
  const ddnsCount = data.value.ddnsRecords.filter((r) => r.source === 'ddns-go').length
  const natterCount = data.value.ddnsRecords.length - ddnsCount
  return [
    { label: '反向代理', tag: 'Caddy', tagTone: 'ok', value: `${activeProxyCount.value} / ${data.value.proxies.length}`, sub: '双端口 :443 · :6888' },
    {
      label: '打洞直通',
      tag: 'Natter',
      tagTone: activeTunnel > 0 ? 'ok' : 'warn',
      value: `${activeTunnel} / ${data.value.tunnels.length}`,
      sub: activeTunnel > 0 ? '爱快内核直通 · 零折返' : '当前均已停用 · 待切换'
    },
    {
      label: '动态域名',
      tag: 'ddns-go',
      tagTone: 'info',
      value: `${data.value.ddnsRecords.length} 条`,
      sub: `${ddnsCount} 本页托管 · ${natterCount} 打洞托管`
    },
    {
      label: '泛域名证书',
      tag: `${data.value.cert.sanCount} SAN`,
      tagTone: 'ok',
      value: `${data.value.cert.daysRemaining} 天`,
      sub: `到期 ${data.value.cert.expiresAt}`
    }
  ]
})

const activeTunnelCount = computed(() =>
  (data.value?.tunnels ?? []).filter((t) => t.enabled).length
)

const tunnelCards = computed<TunnelCardItem[]>(() => {
  if (!data.value) return []
  return [...data.value.tunnels]
    .sort((a, b) => Number(b.enabled) - Number(a.enabled))
    .slice(0, 3)
    .map((t) => {
      const rawPublic = t.publicIp && t.publicPort > 0 ? `${t.publicIp}:${t.publicPort}` : ''
      return {
        id: t.id, name: t.name, protocol: t.protocol, lanPort: t.lanPort, enabled: t.enabled,
        publicAddr: rawPublic,
        displayPublicAddr: rawPublic ? maskHostPort(rawPublic, privacyMode.value) : '',
        targetShort: maskHostPort(t.forwardTarget, privacyMode.value),
        exportKind: t.id === 'wg' ? 'wg' : t.id === 'ss' ? 'ss' : 'web'
      }
    })
})

const webPubPort = computed(() => {
  const web = data.value?.tunnels.find((t) => t.id === 'web')
  return web?.publicPort || 6888
})

const adminQuickItems = computed(() =>
  (data.value?.proxies ?? [])
    .filter((p) => p.mode === 'admin')
    .slice(0, 4)
    .map((p) => ({
      id: p.id,
      name: p.name,
      host: maskDomain(p.host, privacyMode.value),
      tempRemainingSec: p.tempRemainingSec,
      countdownText: formatCountdown(p.tempRemainingSec)
    }))
)

const alwaysQuickItems = computed(() =>
  (data.value?.proxies ?? [])
    .filter((p) => p.mode === 'always')
    .slice(0, 6)
    .map((p) => ({
      id: p.id,
      name: p.name,
      host: maskDomain(p.host, privacyMode.value),
      enabled: p.enabled,
      publicUrl: `https://${p.host}:${webPubPort.value}`
    }))
)

const ddnsSplit = computed(() => {
  const all = data.value?.ddnsRecords ?? []
  const ddns = all.filter((r) => r.source === 'ddns-go')
  const natter = all.filter((r) => r.source !== 'ddns-go')
  const shownNatter = ddnsExpanded.value ? natter : natter.slice(0, 2)
  const items: DdnsSummaryRow[] = [...ddns, ...shownNatter].map((rec) => ({
    key: `${rec.recordType}-${rec.host}-${rec.source}`,
    recordType: rec.recordType,
    host: maskDomain(rec.host, privacyMode.value),
    value: formatRecordValue(rec.value, rec.recordType),
    inSync: rec.inSync
  }))
  return {
    items,
    hiddenCount: Math.max(0, natter.length - shownNatter.length),
    canCollapse: ddnsExpanded.value && natter.length > 2
  }
})

const logCategories = computed(() => {
  const cats = new Set<string>(['ALL'])
  for (const log of data.value?.logs ?? []) {
    if (log.category) cats.add(log.category)
  }
  return [...cats].slice(0, 5)
})

const visibleLogs = computed(() => {
  const list = data.value?.logs ?? []
  const filtered = logFilter.value === 'ALL' ? list : list.filter((l) => l.category === logFilter.value)
  return filtered.slice(0, 5)
})

function formatRecordValue(val: string, recordType: string): string {
  if (!privacyMode.value) return val
  if (recordType === 'AAAA' && val.includes(':')) return maskIpv6(val, true)
  if (/^\d+\.\d+\.\d+\.\d+/.test(val)) return maskHostPort(val, true)
  return val
}

async function loadOverview() {
  try { data.value = await fetchOverview() }
  catch (err) { showToast(err instanceof Error ? err.message : '加载仪表盘失败') }
}

async function copyText(text: string): Promise<boolean> {
  const ok = await copyTextSafely(text)
  if (!ok) { showToast('复制失败，请手动选中文本复制'); return false }
  showToast(privacyMode.value ? '已复制到剪贴板（隐私模式隐藏原文）' : `已复制 ${text}`)
  return true
}

function openExport(item: TunnelCardItem) {
  const [ip, portStr] = item.publicAddr.split(':')
  const activeHost = data.value?.proxies.find((p) => p.enabled)?.host || data.value?.proxies[0]?.host
  exportTitle.value = `导出 ${item.name} 连接配置`
  exportSnippet.value = buildClientExportSnippet({ kind: item.exportKind, publicIp: ip, publicPort: Number(portStr), domain: activeHost })
  exportOpen.value = true
}

async function onEnableTunnel(id: string) {
  try { await updateTunnel(id, { enabled: true }); await loadOverview(); showToast('通道已启用并更新打洞状态') }
  catch (err) { showToast(err instanceof Error ? err.message : '启用通道失败') }
}

async function onToggleTemp(id: string, currentlyOpen: boolean) {
  try {
    await tempOpenProxy(id, currentlyOpen ? 0 : 30)
    await loadOverview()
    showToast(currentlyOpen ? '已立即关停临时入口并重载 Caddy' : '已临时放行 30 分钟，到点自动关停')
  } catch (err) { showToast(err instanceof Error ? err.message : '操作失败') }
}

async function onToggleEnabled(id: string, nextEnabled: boolean) {
  try {
    await updateProxy(id, { enabled: nextEnabled })
    await loadOverview()
    showToast(nextEnabled ? '已启用反代并重载 Caddy' : '已停用反代并重载 Caddy')
  } catch (err) { showToast(err instanceof Error ? err.message : '切换失败') }
}

async function onCreateProxy(payload: ProxyModalSubmit) {
  try { await createProxy(payload); modalOpen.value = false; await loadOverview(); showToast(`已新增 ${payload.name} 并原子重载 Caddy`) }
  catch (err) { showToast(err instanceof Error ? err.message : '新增失败') }
}

async function onCertRenew(force: boolean) {
  try { const res = await renewCert(force); await loadOverview(); showToast(res.message) }
  catch (err) { showToast(err instanceof Error ? err.message : '证书操作失败') }
}

async function onDdnsSync(mode: 'sync' | 'diff') {
  try { const res = await syncDdns(mode); await loadOverview(); showToast(res.message) }
  catch (err) { showToast(err instanceof Error ? err.message : 'DDNS 同步失败') }
}

let tickTimer: ReturnType<typeof setInterval> | null = null
let pollTimer: ReturnType<typeof setInterval> | null = null
function onVisibilityChange() {
  if (document.visibilityState === 'visible') loadOverview()
}
onMounted(() => {
  loadOverview()
  document.addEventListener('visibilitychange', onVisibilityChange)
  pollTimer = setInterval(() => {
    if (document.visibilityState === 'visible') loadOverview()
  }, 30000)
  tickTimer = setInterval(() => {
    if (!data.value) return
    let needRefresh = false
    for (const p of data.value.proxies) {
      if (p.tempRemainingSec > 0) {
        p.tempRemainingSec -= 1
        if (p.tempRemainingSec === 0) needRefresh = true
      }
    }
    if (needRefresh) loadOverview()
  }, 1000)
})
onBeforeUnmount(() => {
  document.removeEventListener('visibilitychange', onVisibilityChange)
  if (tickTimer) clearInterval(tickTimer)
  if (pollTimer) clearInterval(pollTimer)
})
</script>

<template>
  <div v-if="data" class="ov-stack">
    <KpiStrip :items="kpiItems" />

    <div class="bento-row">
      <TunnelCards
        :tunnels="tunnelCards"
        :total-active-count="activeTunnelCount"
        :natter-running="natterRunning"
        @copy="copyText"
        @export="openExport"
        @enable="onEnableTunnel"
        @view-all="router.push('/tunnel')"
      />
      <CertEngineCard
        :primary-domain="maskDomain(data.cert.primaryDomain, privacyMode)"
        :san-count="data.cert.sanCount"
        :days-remaining="data.cert.daysRemaining"
        :expires-at="data.cert.expiresAt"
        :scale-ratio="certScaleRatio(data.cert.daysRemaining)"
        :engines="data.engines"
        @renew="onCertRenew(false)"
        @action="(id) => onCertRenew(id === 'force')"
      />
    </div>

    <div class="bento-row">
      <QuickControlCard
        :total-count="data.proxies.length"
        :active-count="activeProxyCount"
        :admin-items="adminQuickItems"
        :always-items="alwaysQuickItems"
        @add-proxy="modalOpen = true"
        @view-all="router.push('/proxy')"
        @toggle-temp="onToggleTemp"
        @toggle-enabled="onToggleEnabled"
        @copy-url="copyText"
      />

      <DdnsSummaryCard
        :items="ddnsSplit.items"
        :hidden-count="ddnsSplit.hiddenCount"
        :can-collapse="ddnsSplit.canCollapse"
        @sync="onDdnsSync"
        @expand="ddnsExpanded = true"
        @collapse="ddnsExpanded = false"
        @view-all="router.push('/ddns')"
      />
    </div>

    <div class="bento-row">
      <div class="card span-12">
        <div class="card-hd">
          <h2>近期同步流水</h2>
          <div class="seg sm">
            <button
              v-for="cat in logCategories"
              :key="cat"
              type="button"
              :class="{ on: logFilter === cat }"
              @click="logFilter = cat"
            >
              {{ cat === 'ALL' ? '全部' : cat }}
            </button>
          </div>
          <div class="sp" />
          <span class="faint">自动留存最近 200 条</span>
        </div>
        <div v-for="(log, i) in visibleLogs" :key="`${log.timestamp}-${i}`" class="log-row">
          <span class="mono tnum faint">{{ log.timestamp }}</span>
          <span class="tag" :class="log.level">{{ log.category }}</span>
          <span class="trunc">{{ maskFreeText(log.message, privacyMode) }}</span>
          <span class="mono tnum faint num-right">{{ log.durationMs }}ms</span>
        </div>
      </div>
    </div>

    <ProxyModal
      :open="modalOpen"
      :presets="SERVICE_PRESETS"
      :privacy-mode="privacyMode"
      @close="modalOpen = false"
      @submit="onCreateProxy"
    />
    <ClientExportModal
      :open="exportOpen"
      :title="exportTitle"
      :snippet="maskFreeText(exportSnippet, privacyMode)"
      :privacy-mode="privacyMode"
      @close="exportOpen = false"
      @copy="async () => { if (await copyText(exportSnippet)) exportOpen = false }"
    />
  </div>

  <div v-else class="card">正在加载 NetGate 实时状态...</div>
</template>

<style scoped>
.ov-stack { display: flex; flex-direction: column; gap: 16px; }
.log-row {
  display: grid; grid-template-columns: 72px 66px minmax(0, 1fr) 64px;
  align-items: center; gap: 10px; padding: 8px 0;
  border-top: 1px solid var(--line); font-size: 12.5px;
}
.log-row:first-of-type { border-top: 0; }
.num-right { text-align: right; }
</style>
