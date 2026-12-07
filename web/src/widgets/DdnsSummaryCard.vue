<script setup lang="ts">
import SplitActionButton, { type SplitActionOption } from './SplitActionButton.vue'

export interface DdnsSummaryRow {
  key: string
  recordType: string
  host: string
  value: string
  inSync: boolean
}

defineProps<{
  items: readonly DdnsSummaryRow[]
  hiddenCount: number
  canCollapse: boolean
}>()

const emit = defineEmits<{
  sync: [mode: 'sync' | 'diff']
  expand: []
  collapse: []
  viewAll: []
}>()

const ddnsOptions: readonly SplitActionOption[] = [
  { id: 'sync', label: '全量同步 Cloudflare', description: '立即对齐 AAAA / A / TXT' },
  { id: 'diff', label: '仅对比一致性', description: '只读校验，不写入远端记录' }
]
</script>

<template>
  <div class="card span-4">
    <div class="card-hd">
      <h2>动态域名同步</h2>
      <div class="sp" />
      <SplitActionButton
        primary-label="立即同步"
        :options="ddnsOptions"
        @primary="emit('sync', 'sync')"
        @select="(id) => emit('sync', id === 'diff' ? 'diff' : 'sync')"
      />
    </div>

    <div class="ddns-list">
      <div v-for="rec in items" :key="rec.key" class="ddns-row">
        <span class="tag rec-type" :class="rec.recordType === 'AAAA' ? 'info' : 'ok'">{{ rec.recordType }}</span>
        <div class="ddns-mid">
          <div class="ddns-host mono trunc">{{ rec.host }}</div>
          <div class="ddns-val mono tnum trunc">{{ rec.value }}</div>
        </div>
        <span class="tag pill" :class="rec.inSync ? 'ok' : 'warn'">{{ rec.inSync ? '一致' : '待同步' }}</span>
      </div>

      <button
        v-if="hiddenCount > 0"
        type="button"
        class="btn sm subtle expand-btn"
        @click="emit('expand')"
      >
        展开其余 {{ hiddenCount }} 条 Natter 记录 ▾
      </button>
      <button
        v-else-if="canCollapse"
        type="button"
        class="btn sm subtle expand-btn"
        @click="emit('collapse')"
      >
        收起 Natter 记录 ▴
      </button>
    </div>

    <div class="card-foot">
      <span>AAAA 归 ddns-go · A/TXT 归 Natter</span>
      <button type="button" class="btn sm subtle" @click="emit('viewAll')">全部记录</button>
    </div>
  </div>
</template>

<style scoped>
.ddns-list {
  display: flex;
  flex-direction: column;
}
.ddns-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 0;
  border-top: 1px solid var(--line);
}
.ddns-row:first-child {
  border-top: 0;
  padding-top: 2px;
}
.rec-type {
  min-width: 44px;
}
.ddns-mid {
  flex: 1;
  min-width: 0;
}
.ddns-host {
  font-size: 12.5px;
  font-weight: 600;
}
.ddns-val {
  font-size: 11.5px;
  color: var(--ink-faint);
}
.expand-btn {
  width: 100%;
  margin-top: 8px;
}
</style>
