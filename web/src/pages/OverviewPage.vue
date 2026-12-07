<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { fetchHealth } from '../api/client'
import { buildClientExportSnippet } from '../adapters/clientExport'
import SplitActionButton from '../widgets/SplitActionButton.vue'
import ClientExportModal from '../widgets/ClientExportModal.vue'

const apiStatus = ref('演示快照（后端 Phase 1 待接入）')
const exportOpen = ref(false)
const exportSnippet = ref('')

const certOptions = [
  { id: 'check', label: '检查到期与续期', description: '安全检测，近 30 天才签发' },
  { id: 'force', label: '强制重新签发', description: '通过 Cloudflare DNS-01 重签' }
] as const

function openWgExport() {
  exportSnippet.value = buildClientExportSnippet({
    kind: 'wg',
    publicIp: '198.51.100.42',
    publicPort: 37959
  })
  exportOpen.value = true
}

function copyText(text: string) {
  navigator.clipboard?.writeText(text).catch(() => {})
  exportOpen.value = false
}

onMounted(async () => {
  try {
    const h = await fetchHealth()
    if (h) apiStatus.value = `后端在线 ${h.version} · API v${h.apiLevel}`
  } catch {
    // Keep offline preview status until Go API server is running.
  }
})
</script>

<template>
  <div class="ov-wrap">
    <div class="bento-row">
      <div class="card span-8">
        <div class="card-hd">
          <h2>实时公网通道</h2>
          <span class="tag ok pill">{{ apiStatus }}</span>
        </div>
        <div class="tile-row">
          <div class="tile">
            <strong>Web 反代入口</strong>
            <code class="mono tnum">198.51.100.42:38264</code>
          </div>
          <div class="tile">
            <strong>SS 回家</strong>
            <code class="mono tnum">198.51.100.42:38262</code>
          </div>
          <div class="tile">
            <strong>WG 回家</strong>
            <code class="mono tnum">198.51.100.42:37959</code>
            <button type="button" class="btn sm ghost" @click="openWgExport">导出连接</button>
          </div>
        </div>
      </div>

      <div class="card span-4">
        <div class="card-hd">
          <h2>TLS 证书与三内核</h2>
          <SplitActionButton
            primary-label="立即续期"
            :options="certOptions"
            @primary="() => {}"
            @select="() => {}"
          />
        </div>
        <div class="tile">
          <span class="mono">*.example.com</span>
          <span class="tag ok pill tnum">剩余 68 天</span>
        </div>
      </div>
    </div>

    <ClientExportModal
      :open="exportOpen"
      title="导出 WireGuard 客户端配置"
      :snippet="exportSnippet"
      @close="exportOpen = false"
      @copy="copyText"
    />
  </div>
</template>

<style scoped>
.ov-wrap {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.bento-row {
  display: grid;
  grid-template-columns: repeat(12, minmax(0, 1fr));
  gap: 16px;
  align-items: stretch;
}
.span-8 {
  grid-column: span 8;
}
.span-4 {
  grid-column: span 4;
}
.card-hd {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}
.card-hd h2 {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
}
.tile-row {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}
@media (max-width: 1120px) {
  .span-8,
  .span-4 {
    grid-column: span 12;
  }
}
@media (max-width: 780px) {
  .tile-row {
    grid-template-columns: 1fr;
  }
}
</style>
