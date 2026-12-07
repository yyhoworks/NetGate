<script setup lang="ts">
defineProps<{
  netInterface: string
  localIpv6Display: string
  hasIpv6: boolean
  ipv6Reg: string
  syncedAt: string
  ddnsTtl: number
  ddnsIntervalSec: number
  cfTokenReady: boolean
  ddnsCount: number
  natterCount: number
  ddnsAllInSync: boolean
}>()

const emit = defineEmits<{
  copyIpv6: []
  editPolicy: []
}>()
</script>

<template>
  <div class="tele-strip">
    <div class="card tele-card">
      <div class="tele-k">
        <span>本机探测公网 IPv6</span>
        <span class="layer-pill readonly">只读探测 · {{ netInterface }}</span>
      </div>
      <div class="tele-v">
        <span class="mono tnum trunc">{{ localIpv6Display }}</span>
        <button v-if="hasIpv6" type="button" class="btn sm subtle mini-btn" @click="emit('copyIpv6')">复制</button>
      </div>
      <div class="tele-sub">
        <span>匹配规则 <code class="mono">{{ ipv6Reg || '@1' }}</code></span>
        <span>·</span>
        <span>最近检查 <span class="mono tnum">{{ syncedAt }}</span></span>
      </div>
    </div>

    <div class="card tele-card">
      <div class="tele-k">
        <span>ddns-go 全局调度策略</span>
        <button type="button" class="btn sm ghost mini-btn" @click="emit('editPolicy')">调整策略</button>
      </div>
      <div class="tele-v tnum">
        <span>TTL {{ ddnsTtl }}s</span>
        <span class="faint">/</span>
        <span>每 {{ ddnsIntervalSec }}s</span>
      </div>
      <div class="tele-sub">
        <span class="tag pill" :class="cfTokenReady ? 'ok' : 'warn'">
          {{ cfTokenReady ? 'CF Token 就绪' : '待填 CF Token' }}
        </span>
        <span>作用于全部启用任务</span>
      </div>
    </div>

    <div class="card tele-card">
      <div class="tele-k">
        <span>Cloudflare 记录归属</span>
        <span class="layer-pill readonly">只读统计</span>
      </div>
      <div class="tele-v tnum">
        <span>{{ ddnsCount }} 条本页托管</span>
        <span class="faint">·</span>
        <span class="muted">{{ natterCount }} 条打洞托管</span>
      </div>
      <div class="tele-sub">
        <span class="tag pill" :class="ddnsAllInSync ? 'ok' : 'warn'">
          {{ ddnsAllInSync ? 'ddns-go 一致' : 'ddns-go 待同步' }}
        </span>
        <span>Natter 记录在打洞页配置</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.tele-strip {
  display: grid;
  grid-template-columns: 1.45fr 1fr 1fr;
  gap: 16px;
}
.tele-card {
  padding: 14px 18px;
  gap: 6px;
}
.tele-k {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 12px;
  font-weight: 600;
  color: var(--ink-faint);
}
.tele-v {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 15px;
  font-weight: 700;
  min-width: 0;
}
.tele-sub {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  font-size: 12px;
  color: var(--ink-muted);
}
.mini-btn {
  height: 24px;
  padding: 0 9px;
  font-size: 11.5px;
}
@media (max-width: 1080px) {
  .tele-strip {
    grid-template-columns: 1fr;
  }
}
</style>
