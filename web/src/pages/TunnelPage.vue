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
import { maskDomain, maskFreeText, maskHostPort } from '../adapters/privacy'
import { copyTextSafely } from '../composables/useClipboard'
import { usePrivacyMode } from '../composables/usePrivacyMode'
import { useToast } from '../composables/useToast'
import ClientExportModal from '../widgets/ClientExportModal.vue'
import TunnelModal, { type TunnelModalSubmit } from '../widgets/TunnelModal.vue'

const { showToast } = useToast()
const { privacyMode } = usePrivacyMode()

const tunnels = ref<TunnelRule[]>([])
const proxies = ref<ProxyRule[]>([])
const modalOpen = ref(false)
const editingTunnel = ref<TunnelRule | null>(null)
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

function openCreate() {
  editingTunnel.value = null
  modalOpen.value = true
}

function openEdit(rule: TunnelRule) {
  editingTunnel.value = rule
  modalOpen.value = true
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

async function onSubmitModal(payload: TunnelModalSubmit) {
  try {
    if (payload.id) {
      await updateTunnel(payload.id, {
        name: payload.name,
        protocol: payload.protocol,
        lanPort: payload.lanPort,
        forwardTarget: payload.forwardTarget,
        enabled: payload.enabled,
        stunServer: payload.stunServer,
        dnsARecords: payload.dnsARecords,
        dnsTxtRecords: payload.dnsTxtRecords,
        webhookEnabled: payload.webhookEnabled,
        telegramEnabled: payload.telegramEnabled,
        notifyTemplate: payload.notifyTemplate
      })
      showToast(`已更新打洞通道 ${payload.name}`)
    } else {
      await createTunnel({
        name: payload.name,
        protocol: payload.protocol,
        lanPort: payload.lanPort,
        forwardTarget: payload.forwardTarget,
        enabled: payload.enabled,
        stunServer: payload.stunServer,
        dnsARecords: payload.dnsARecords,
        dnsTxtRecords: payload.dnsTxtRecords,
        webhookEnabled: payload.webhookEnabled,
        telegramEnabled: payload.telegramEnabled,
        notifyTemplate: payload.notifyTemplate
      })
      showToast(`已新增打洞通道 ${payload.name}`)
    }
    modalOpen.value = false
    editingTunnel.value = null
    await load()
  } catch (err) {
    showToast(err instanceof Error ? err.message : '保存通道失败')
  }
}

async function onToggle(rule: TunnelRule) {
  try {
    await updateTunnel(rule.id, { enabled: !rule.enabled })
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

async function copyText(text: string) {
  const ok = await copyTextSafely(text)
  if (!ok) { showToast('复制失败，请手动选中配置文本复制'); return }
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
      <button type="button" class="btn sm pri" @click="openCreate">+ 新增通道</button>
    </div>

    <div class="tbl-wrap">
      <table class="tbl">
        <thead>
          <tr>
            <th>通道 / STUN 服务器</th>
            <th>协议 / 固定内网口</th>
            <th>公网打洞地址</th>
            <th>爱快 DNAT 目标</th>
            <th>DNS / 联动</th>
            <th class="num">操作 / 开关</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="t in tunnels" :key="t.id" :class="{ 'row-disabled': !t.enabled }">
            <td>
              <strong class="rule-title">{{ t.name }}</strong>
              <span v-if="!t.enabled" class="tag pill off-gap">已停用</span>
              <div class="mono faint sub-txt">{{ t.stunServer }}</div>
            </td>
            <td class="mono tnum">{{ t.protocol }} :{{ t.lanPort }}</td>
            <td class="mono tnum">
              {{ t.enabled && t.publicIp ? maskHostPort(`${t.publicIp}:${t.publicPort}`, privacyMode) : '等待上报' }}
            </td>
            <td class="mono tnum">{{ maskHostPort(t.forwardTarget, privacyMode) }}</td>
            <td>
              <div class="tag-list">
                <span v-for="s in t.syncTargets" :key="s" class="tag">{{ s }}</span>
              </div>
              <div v-if="t.dnsARecords.length || t.dnsTxtRecords.length" class="mono faint sub-txt">
                {{
                  [
                    ...t.dnsARecords.map((h) => `A:${maskDomain(h, privacyMode)}`),
                    ...t.dnsTxtRecords.map((h) => `TXT:${maskDomain(h, privacyMode)}`)
                  ].join(' · ')
                }}
              </div>
            </td>
            <td class="num">
              <div class="row-acts">
                <button type="button" class="btn sm ghost" @click="openEdit(t)">编辑</button>
                <button
                  v-if="t.enabled && t.publicIp && t.publicPort > 0"
                  type="button"
                  class="btn sm subtle"
                  @click="openExport(t)"
                >
                  导出配置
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

    <div class="card-foot">
      <span>端口变化触发事务管道：爱快静态 DNAT → Cloudflare A/TXT → Webhook → Telegram</span>
      <span class="mono">Natter 仅发心跳保活，不转发业务流量</span>
    </div>

    <TunnelModal :open="modalOpen" :editing="editingTunnel" :privacy-mode="privacyMode" @close="modalOpen = false" @submit="onSubmitModal" />

    <ClientExportModal
      :open="exportOpen"
      :title="exportTitle"
      :snippet="maskFreeText(exportSnippet, privacyMode)"
      :privacy-mode="privacyMode"
      @close="exportOpen = false"
      @copy="() => copyText(exportSnippet)"
    />
  </div>
</template>

<style scoped>
.tag-list {
  display: inline-flex;
  gap: 5px;
  flex-wrap: wrap;
}
.sub-txt {
  font-size: 11.5px;
  margin-top: 3px;
}
.off-gap {
  margin-left: 6px;
}
.row-acts {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
</style>
