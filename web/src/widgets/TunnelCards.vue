<script setup lang="ts">
import { Copy } from '@lucide/vue'

export interface TunnelCardItem {
  id: string
  name: string
  protocol: string
  lanPort: number
  enabled: boolean
  publicAddr: string
  displayPublicAddr: string
  targetShort: string
  exportKind: 'wg' | 'ss' | 'web'
}

defineProps<{
  tunnels: readonly TunnelCardItem[]
  totalActiveCount: number
  natterRunning: boolean
}>()

const emit = defineEmits<{
  copy: [addr: string]
  export: [item: TunnelCardItem]
  enable: [id: string]
  viewAll: []
}>()
</script>

<template>
  <div class="card span-8">
    <div class="card-hd">
      <h2>实时公网通道</h2>
      <span class="layer-pill readonly">
        {{ totalActiveCount > 0 ? `${totalActiveCount} 路在线` : '停用预览态' }}
      </span>
      <div class="sp" />
      <button type="button" class="btn sm subtle" @click="emit('viewAll')">全部通道</button>
    </div>

    <div v-if="tunnels.length > 0" class="tunnel-grid">
      <div v-for="item in tunnels" :key="item.id" class="tile" :class="{ 'tun-stopped': !item.enabled }">
        <div class="tunnel-head">
          <span class="tunnel-name trunc">{{ item.name }}</span>
          <span class="tag pill tnum" :class="item.enabled ? 'ok' : ''">
            {{ item.enabled ? `${item.protocol} :${item.lanPort}` : '已停用' }}
          </span>
        </div>

        <button
          v-if="item.enabled && item.publicAddr"
          type="button"
          class="addr-bar"
          title="点击复制公网地址"
          @click="emit('copy', item.publicAddr)"
        >
          <code class="mono tnum trunc">{{ item.displayPublicAddr }}</code>
          <Copy :size="13" />
        </button>
        <div v-else class="stopped-meta">
          <div class="mono tnum faint">内网口 {{ item.protocol }} :{{ item.lanPort }}</div>
          <div class="mono tnum faint trunc">目标 {{ item.targetShort }}</div>
        </div>

        <div class="tunnel-foot">
          <span class="mono tnum trunc">{{ item.enabled ? `→ ${item.targetShort}` : '静态内核 DNAT' }}</span>
          <button
            v-if="item.enabled && item.publicAddr"
            type="button"
            class="link-act"
            @click="emit('export', item)"
          >
            导出连接
          </button>
          <button v-else type="button" class="btn sm subtle enable-btn" @click="emit('enable', item.id)">
            启用
          </button>
        </div>
      </div>
    </div>

    <div v-else class="tile empty-tun">
      <strong>尚未配置打洞通道</strong>
      <span class="faint">点击右上角「全部通道」新增 STUN 通道，配合爱快静态 DNAT 实现零用户态折返直通。</span>
    </div>

    <div class="card-foot">
      <span>
        {{
          totalActiveCount > 0
            ? '点击地址直接复制 · 静态内核 DNAT 直通目标主机零折返'
            : '当前通道处于停用切换窗口，可点击单路「启用」或前往打洞页统一管理'
        }}
      </span>
      <span class="tag pill" :class="natterRunning ? 'ok' : 'warn'">
        {{ natterRunning ? 'Natter 保活在线' : 'Natter 内核已停止' }}
      </span>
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
.tun-stopped .tunnel-name {
  text-decoration: line-through;
  color: var(--ink-faint);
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
.stopped-meta {
  display: flex;
  flex-direction: column;
  gap: 3px;
  font-size: 12px;
  padding: 2px 0;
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
.enable-btn {
  height: 26px;
  padding: 0 10px;
  font-size: 11.5px;
}
.empty-tun {
  flex: 1;
  justify-content: center;
}
@media (max-width: 720px) {
  .tunnel-grid {
    grid-template-columns: 1fr;
  }
}
</style>
