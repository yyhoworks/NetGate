<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  createProxy,
  fetchOverview,
  renewCert,
  syncDdns,
  tempOpenProxy,
  updateProxy,
  type OverviewData
} from '../api/client'
import { buildClientExportSnippet } from '../adapters/clientExport'
import { SERVICE_PRESETS } from '../adapters/servicePresets'
import { certScaleRatio, countActiveProxies, formatCountdown } from '../adapters/formatters'
import { useToast } from '../composables/useToast'
import KpiStrip, { type KpiCardItem } from '../widgets/KpiStrip.vue'
import TunnelCards, { type TunnelCardItem } from '../widgets/TunnelCards.vue'
import CertEngineCard from '../widgets/CertEngineCard.vue'
import QuickControlCard from '../widgets/QuickControlCard.vue'
import SplitActionButton from '../widgets/SplitActionButton.vue'
import ClientExportModal from '../widgets/ClientExportModal.vue'
import ProxyDrawer, { type DrawerProxySubmit } from '../widgets/ProxyDrawer.vue'

const router = useRouter()
const { showToast } = useToast()

const data = ref<OverviewData | null>(null)
const drawerOpen = ref(false)
const exportOpen = ref(false)
const exportTitle = ref('导出客户端连接配置')
const exportSnippet = ref('')

const ddnsOptions = [
  { id: 'sync', label: '全量同步 Cloudflare', description: '立即对齐 AAAA / A / TXT' },
  { id: 'diff', label: '仅对比一致性', description: '只读校验，不写入远端记录' }
] as const

const kpiItems = computed<KpiCardItem[]>(() => {
  if (!data.value) return []
  const activeProxy = countActiveProxies(data.value.proxies)
  const activeTunnel = data.value.tunnels.filter((t) => t.enabled).length
  return [
    { label: '反向代理', tag: 'Caddy', value: `${activeProxy} / ${data.value.proxies.length}`, sub: '双端口 :443 · :6888' },
    { label: '打洞直通', tag: 'Natter', value: `${activeTunnel} / ${data.value.tunnels.length}`, sub: '爱快内核直通 · 零折返' },
    { label: '动态域名', tag: 'ddns-go', value: `${data.value.ddnsRecords.length} 条`, sub: 'AAAA · A · TXT 全部一致' },
    { label: '泛域名证书', tag: `${data.value.cert.sanCount} SAN`, value: `${data.value.cert.daysRemaining} 天`, sub: '自动续期正常' }
  ]
})

const tunnelCards = computed<TunnelCardItem[]>(() => {
  if (!data.value) return []
  return data.value.tunnels
    .filter((t) => t.enabled)
    .slice(0, 3)
    .map((t) => ({
      id: t.id,
      name: t.name,
      protocol: t.protocol,
      lanPort: t.lanPort,
      publicAddr: `${t.publicIp}:${t.publicPort}`,
      targetShort: t.forwardTarget.replace('192.168.1.', '.'),
      exportKind: t.id === 'wg' ? 'wg' : t.id === 'ss' ? 'ss' : 'web'
    }))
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
      host: p.host,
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
      host: p.host,
      enabled: p.enabled,
      publicUrl: `https://${p.host}:${webPubPort.value}`
    }))
)

async function loadOverview() {
  try {
    data.value = await fetchOverview()
  } catch (err) {
    showToast(err instanceof Error ? err.message : '加载仪表盘失败')
  }
}

function copyText(text: string) {
  navigator.clipboard?.writeText(text).catch(() => {})
  showToast(`已复制 ${text}`)
}

function openExport(item: TunnelCardItem) {
  const [ip, portStr] = item.publicAddr.split(':')
  const activeHost = data.value?.proxies.find((p) => p.enabled)?.host || data.value?.proxies[0]?.host
  exportTitle.value = `导出 ${item.name} 连接配置`
  exportSnippet.value = buildClientExportSnippet({
    kind: item.exportKind,
    publicIp: ip,
    publicPort: Number(portStr),
    domain: activeHost
  })
  exportOpen.value = true
}

async function onToggleTemp(id: string, currentlyOpen: boolean) {
  try {
    await tempOpenProxy(id, currentlyOpen ? 0 : 30)
    await loadOverview()
    showToast(currentlyOpen ? '已立即关停临时入口并重载 Caddy' : '已临时放行 30 分钟，到点自动关停')
  } catch (err) {
    showToast(err instanceof Error ? err.message : '操作失败')
  }
}

async function onToggleEnabled(id: string, nextEnabled: boolean) {
  try {
    await updateProxy(id, { enabled: nextEnabled })
    await loadOverview()
    showToast(nextEnabled ? '已启用反代并重载 Caddy' : '已停用反代并重载 Caddy')
  } catch (err) {
    showToast(err instanceof Error ? err.message : '切换失败')
  }
}

async function onCreateProxy(payload: DrawerProxySubmit) {
  try {
    await createProxy(payload)
    drawerOpen.value = false
    await loadOverview()
    showToast(`已新增 ${payload.name} 并原子重载 Caddy`)
  } catch (err) {
    showToast(err instanceof Error ? err.message : '新增失败')
  }
}

async function onCertRenew(force: boolean) {
  try {
    const res = await renewCert(force)
    await loadOverview()
    showToast(res.message)
  } catch (err) {
    showToast(err instanceof Error ? err.message : '证书操作失败')
  }
}

async function onDdnsSync(mode: 'sync' | 'diff') {
  try {
    const res = await syncDdns(mode)
    await loadOverview()
    showToast(res.message)
  } catch (err) {
    showToast(err instanceof Error ? err.message : 'DDNS 同步失败')
  }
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
        @copy="copyText"
        @export="openExport"
        @view-all="router.push('/tunnel')"
      />
      <CertEngineCard
        :primary-domain="data.cert.primaryDomain"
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
        :admin-items="adminQuickItems"
        :always-items="alwaysQuickItems"
        @add-proxy="drawerOpen = true"
        @view-all="router.push('/proxy')"
        @toggle-temp="onToggleTemp"
        @toggle-enabled="onToggleEnabled"
        @copy-url="copyText"
      />

      <div class="card span-5">
        <div class="card-hd">
          <h2>动态域名同步</h2>
          <div class="sp" />
          <SplitActionButton
            primary-label="立即同步"
            :options="ddnsOptions"
            @primary="onDdnsSync('sync')"
            @select="(id) => onDdnsSync(id === 'diff' ? 'diff' : 'sync')"
          />
        </div>

        <div class="ddns-list">
          <div v-for="rec in data.ddnsRecords" :key="`${rec.recordType}-${rec.host}`" class="ddns-row">
            <span class="tag" :class="rec.recordType === 'AAAA' ? 'info' : 'ok'">{{ rec.recordType }}</span>
            <div class="ddns-mid">
              <div class="ddns-host mono trunc">{{ rec.host }}</div>
              <div class="ddns-val mono tnum trunc">{{ rec.value }}</div>
            </div>
            <span class="tag ok pill">{{ rec.inSync ? '一致' : '待同步' }}</span>
          </div>
        </div>

        <div class="card-foot">
          <span>AAAA 归 ddns-go · A/TXT 归 Natter</span>
          <button type="button" class="btn sm subtle" @click="router.push('/ddns')">全部记录</button>
        </div>
      </div>
    </div>

    <div class="bento-row">
      <div class="card span-12">
        <div class="card-hd">
          <h2>近期同步流水</h2>
          <div class="sp" />
          <span class="faint">自动留存最近 200 条</span>
        </div>
        <div v-for="(log, i) in data.logs.slice(0, 5)" :key="`${log.timestamp}-${i}`" class="log-row">
          <span class="mono tnum faint">{{ log.timestamp }}</span>
          <span class="tag" :class="log.level">{{ log.category }}</span>
          <span class="trunc">{{ log.message }}</span>
          <span class="mono tnum faint num-right">{{ log.durationMs }}ms</span>
        </div>
      </div>
    </div>

    <ProxyDrawer :open="drawerOpen" :presets="SERVICE_PRESETS" @close="drawerOpen = false" @submit="onCreateProxy" />
    <ClientExportModal
      :open="exportOpen"
      :title="exportTitle"
      :snippet="exportSnippet"
      @close="exportOpen = false"
      @copy="(txt) => { copyText(txt); exportOpen = false }"
    />
  </div>

  <div v-else class="card">正在加载 NetGate 实时状态...</div>
</template>

<style scoped>
.ov-stack {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.ddns-list {
  display: flex;
  flex-direction: column;
  flex: 1;
}
.ddns-row {
  display: grid;
  grid-template-columns: 48px minmax(0, 1fr) auto;
  align-items: center;
  gap: 10px;
  padding: 8px 0;
  border-top: 1px solid var(--line);
}
.ddns-row:first-child {
  border-top: 0;
  padding-top: 2px;
}
.ddns-mid {
  min-width: 0;
}
.ddns-host {
  font-size: 12.5px;
  font-weight: 600;
}
.ddns-val {
  font-size: 11.5px;
  color: var(--ink-faint);
  margin-top: 1px;
}
.log-row {
  display: grid;
  grid-template-columns: 64px 62px minmax(0, 1fr) 58px;
  align-items: center;
  gap: 10px;
  padding: 8px 0;
  border-top: 1px solid var(--line);
  font-size: 12.5px;
}
.log-row:first-child {
  border-top: 0;
  padding-top: 2px;
}
.num-right {
  text-align: right;
}
</style>
