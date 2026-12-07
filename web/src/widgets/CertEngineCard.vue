<script setup lang="ts">
import SplitActionButton, { type SplitActionOption } from './SplitActionButton.vue'

export interface EngineRow {
  name: string
  version: string
  running: boolean
  memoryMb: number
}

defineProps<{
  primaryDomain: string
  sanCount: number
  daysRemaining: number
  expiresAt: string
  scaleRatio: number
  engines: readonly EngineRow[]
}>()

const emit = defineEmits<{
  renew: []
  action: [id: string]
}>()

const certOptions: readonly SplitActionOption[] = [
  { id: 'check', label: '检查到期与续期', description: '安全检测，近 30 天才触发签发' },
  { id: 'force', label: '强制重新签发', description: '通过 Cloudflare DNS-01 立即重签' }
]
</script>

<template>
  <div class="card span-4">
    <div class="card-hd">
      <h2>TLS 证书与三内核</h2>
      <div class="sp" />
      <SplitActionButton
        primary-label="立即续期"
        :options="certOptions"
        @primary="emit('renew')"
        @select="(id) => emit('action', id)"
      />
    </div>

    <div class="tile">
      <div class="cert-head">
        <span class="mono domain-text">{{ primaryDomain }}</span>
        <span class="tag ok pill tnum">剩余 {{ daysRemaining }} 天</span>
      </div>
      <div class="bar-track">
        <div class="bar-fill" :style="{ transform: `scaleX(${scaleRatio})` }" />
      </div>
      <div class="cert-meta faint">
        <span>Let's Encrypt · {{ sanCount }} SAN</span>
        <span class="mono tnum">{{ expiresAt }}</span>
      </div>
    </div>

    <div class="engine-list">
      <div v-for="eng in engines" :key="eng.name" class="hairline-row">
        <span>
          <strong>{{ eng.name }}</strong>
          <span class="faint mono ver-gap">{{ eng.version }}</span>
        </span>
        <span class="tag tnum" :class="eng.running ? 'ok' : 'warn'">
          {{ eng.running ? `运行中 · ${eng.memoryMb}M` : '已停止' }}
        </span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.cert-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.domain-text {
  font-weight: 600;
}
.cert-meta {
  display: flex;
  justify-content: space-between;
  font-size: 11.5px;
}
.ver-gap {
  margin-left: 6px;
}
</style>
