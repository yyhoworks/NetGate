<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { listTunnels, reportTunnelEvent, updateTunnel, type TunnelRule } from '../api/client'
import { buildClientExportSnippet } from '../adapters/clientExport'
import { useToast } from '../composables/useToast'
import ClientExportModal from '../widgets/ClientExportModal.vue'

const { showToast } = useToast()
const tunnels = ref<TunnelRule[]>([])
const exportOpen = ref(false)
const exportTitle = ref('')
const exportSnippet = ref('')

async function load() {
  try {
    tunnels.value = await listTunnels()
  } catch (err) {
    showToast(err instanceof Error ? err.message : '加载打洞通道失败')
  }
}

function openExport(rule: TunnelRule) {
  const kind = rule.id === 'wg' ? 'wg' : rule.id === 'ss' ? 'ss' : 'web'
  exportTitle.value = `导出 ${rule.name} 连接配置`
  exportSnippet.value = buildClientExportSnippet({
    kind,
    publicIp: rule.publicIp,
    publicPort: rule.publicPort
  })
  exportOpen.value = true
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

async function onSimulateHook() {
  const nextPort = 30000 + Math.floor(Math.random() * 19000)
  try {
    const res = await reportTunnelEvent({
      tunnelId: 'web',
      protocol: 'TCP',
      publicIp: '198.51.100.42',
      publicPort: nextPort
    })
    await load()
    showToast(res.changed ? `已通过 STUN 回调更新 Web 端口至 ${res.publicAddr}` : '端口未变化（已幂等去重）')
  } catch (err) {
    showToast(err instanceof Error ? err.message : '回调失败')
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
      <button type="button" class="btn sm subtle" @click="onSimulateHook">模拟 Natter 回调</button>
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
            <th class="num">导出 / 开关</th>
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
