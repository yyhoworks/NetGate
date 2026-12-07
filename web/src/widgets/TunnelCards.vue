<script setup lang="ts">
import { Copy } from '@lucide/vue'

export interface TunnelCardItem {
  id: string
  name: string
  protocol: string
  lanPort: number
  publicAddr: string
  targetShort: string
  exportKind: 'wg' | 'ss' | 'web'
}

defineProps<{
  tunnels: readonly TunnelCardItem[]
}>()

const emit = defineEmits<{
  copy: [addr: string]
  export: [item: TunnelCardItem]
  viewAll: []
}>()
</script>

<template>
  <div class="card span-8">
    <div class="card-hd">
      <h2>实时公网通道</h2>
      <div class="sp" />
      <button type="button" class="btn sm subtle" @click="emit('viewAll')">全部通道</button>
    </div>

    <div class="tunnel-grid">
      <div v-for="item in tunnels" :key="item.id" class="tile">
        <div class="tunnel-head">
          <span class="tunnel-name">{{ item.name }}</span>
          <span class="tag pill tnum">{{ item.protocol }} :{{ item.lanPort }}</span>
        </div>

        <button
          type="button"
          class="addr-bar"
          title="点击复制公网地址"
          @click="emit('copy', item.publicAddr)"
        >
          <code class="mono tnum trunc">{{ item.publicAddr }}</code>
          <Copy :size="13" />
        </button>

        <div class="tunnel-foot">
          <span class="mono tnum trunc">→ {{ item.targetShort }}</span>
          <button type="button" class="link-act" @click="emit('export', item)">导出连接</button>
        </div>
      </div>
    </div>

    <div class="card-foot">
      <span>点击地址直接复制 · 静态内核 DNAT 直通目标主机零折返</span>
      <span class="mono tnum">Natter 保活在线</span>
    </div>
  </div>
</template>

<style scoped>
.tunnel-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
  flex: 1;
}
.tunnel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}
.tunnel-name {
  font-size: 13.5px;
  font-weight: 600;
}
.addr-bar {
  border: 0;
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  background: var(--card);
  border-radius: 9px;
  padding: 7px 10px;
  color: var(--ink);
  text-align: left;
}
.addr-bar:hover {
  box-shadow: 0 0 0 1px var(--line-strong);
}
.addr-bar code {
  font-size: 12.5px;
  font-weight: 600;
}
.tunnel-foot {
  margin-top: auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  font-size: 11.5px;
  color: var(--ink-faint);
}
.link-act {
  border: 0;
  background: transparent;
  color: var(--tint-ink);
  font-size: 12px;
  font-weight: 500;
  padding: 2px 6px;
  border-radius: 6px;
}
.link-act:hover {
  background: var(--tint-bg);
}
@media (max-width: 900px) {
  .tunnel-grid {
    grid-template-columns: 1fr;
  }
}
</style>
