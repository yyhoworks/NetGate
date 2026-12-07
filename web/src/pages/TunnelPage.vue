<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  createTunnel,
  deleteTunnel,
  listProxies,
  listTunnels,
  updateTunnel,
  type ProxyRule,
  type TunnelRule
} from '../api/client'
import { buildClientExportSnippet } from '../adapters/clientExport'
import { useToast } from '../composables/useToast'
import ClientExportModal from '../widgets/ClientExportModal.vue'
import TunnelDrawer, { type DrawerTunnelSubmit } from '../widgets/TunnelDrawer.vue'

const { showToast } = useToast()
const tunnels = ref<TunnelRule[]>([])
const proxies = ref<ProxyRule[]>([])
const drawerOpen = ref(false)
const exportOpen = ref(false)
const exportTitle = ref('')
const exportSnippet = ref('')

const primaryWebHost = computed(
  () => proxies.value.find((p) => p.enabled)?.host || proxies.value[0]?.host || ''
)

async function load() {
  try {
    const [tList, pList] = await Promise.all([listTunnels(), listProxies()])
    tunnels.value = tList
    proxies.value = pList
  } catch (err) {
    showToast(err instanceof Error ? err.message : '加载打洞通道失败')
  }
}

function openExport(rule: TunnelRule) {
  const kind = rule.id === 'wg' ? 'wg' : rule.id === 'ss' ? 'ss' : 'web'
  if (kind === 'web' && !primaryWebHost.value) {
    showToast('暂无可用的反向代理域名，请先在反向代理页配置域名')
    return
  }
  exportTitle.value = `导出 ${rule.name} 连接配置`
  exportSnippet.value = buildClientExportSnippet({
    kind,
    publicIp: rule.publicIp,
    publicPort: rule.publicPort,
    domain: primaryWebHost.value || undefined
  })
  exportOpen.value = true
}

async function onCreate(payload: DrawerTunnelSubmit) {
  try {
    await createTunnel(payload)
    drawerOpen.value = false
    await load()
    showToast(`已新增打洞通道 ${payload.name}`)
  } catch (err) {
    showToast(err instanceof Error ? err.message : '新增通道失败')
  }
}

async function onToggle(rule: TunnelRule) {
  try {
    await updateTunnel(rule.id, !rule.enabled)
    await load()
    showToast(`${rule.name} 已${rule.enabled ? '停用' : '启用'}`)
  } catch (err) {
    showToast(err instanceof Error ? err.message : '切换通道失败')
  }
}

async function onDelete(rule: TunnelRule) {
  if (!window.confirm(`确定删除打洞通道「${rule.name}」吗？`)) return
  try {
    await deleteTunnel(rule.id)
    await load()
    showToast(`已删除 ${rule.name}`)
  } catch (err) {
    showToast(err instanceof Error ? err.message : '删除通道失败')
  }
}

function copyText(text: string) {
  navigator.clipboard?.writeText(text).catch(() => {})
  showToast('已复制客户端连接配置')
  exportOpen.value = false
}

onMounted(load)
</script>

<template>
  <div class="card">
    <div class="card-hd">
      <h2>STUN 打洞与爱快静态内核 DNAT</h2>
      <div class="sp" />
      <span class="tag ok pill">Natter 仅保活 · 零用户态折返</span>
      <button type="button" class="btn sm pri" @click="drawerOpen = true">+ 新增通道</button>
    </div>

    <div class="tbl-wrap">
      <table class="tbl">
        <thead>
          <tr>
            <th>通道名称</th>
            <th>协议 / 固定内网口</th>
            <th>公网打洞地址</th>
            <th>爱快静态 DNAT 直通目标</th>
            <th>联动目标</th>
            <th class="num">操作 / 开关</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="t in tunnels" :key="t.id" :class="{ 'row-disabled': !t.enabled }">
            <td>
              <strong class="rule-title">{{ t.name }}</strong>
              <span v-if="!t.enabled" class="tag pill off-gap">已停用</span>
            </td>
            <td class="mono tnum">{{ t.protocol }} :{{ t.lanPort }}</td>
            <td class="mono tnum">{{ t.enabled && t.publicIp ? `${t.publicIp}:${t.publicPort}` : '未启用' }}</td>
            <td class="mono tnum">{{ t.forwardTarget }}</td>
            <td>
              <span v-for="s in t.syncTargets" :key="s" class="tag sync-gap">{{ s }}</span>
            </td>
            <td class="num">
              <div class="row-acts">
                <button
                  v-if="t.enabled && t.publicIp && t.publicPort > 0"
                  type="button"
                  class="btn sm ghost"
                  @click="openExport(t)"
                >
                  导出连接
                </button>
                <button type="button" class="btn sm subtle" @click="onDelete(t)">删除</button>
                <button
                  type="button"
                  class="sw"
                  :class="{ on: t.enabled }"
                  role="switch"
                  :aria-checked="t.enabled"
                  :aria-label="`切换 ${t.name}`"
                  @click="onToggle(t)"
                />
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <TunnelDrawer :open="drawerOpen" @close="drawerOpen = false" @submit="onCreate" />
    <ClientExportModal
      :open="exportOpen"
      :title="exportTitle"
      :snippet="exportSnippet"
      @close="exportOpen = false"
      @copy="copyText"
    />
  </div>
</template>

<style scoped>
.off-gap {
  margin-left: 6px;
}
.sync-gap {
  margin-right: 4px;
}
.row-acts {
  display: inline-flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
}
</style>
