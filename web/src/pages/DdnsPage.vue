<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { listDdnsRecords, type DdnsRecord } from '../api/client'
import { useToast } from '../composables/useToast'

const { showToast } = useToast()
const tab = ref<'records' | 'engine'>('records')
const syncedAt = ref('--:--')
const records = ref<DdnsRecord[]>([])

onMounted(async () => {
  try {
    const res = await listDdnsRecords()
    syncedAt.value = res.syncedAt
    records.value = res.items
  } catch (err) {
    showToast(err instanceof Error ? err.message : '加载 DDNS 记录失败')
  }
})
</script>

<template>
  <div class="ddns-wrap">
    <div class="tabs">
      <button type="button" :class="{ on: tab === 'records' }" @click="tab = 'records'">同步记录 ({{ records.length }})</button>
      <button type="button" :class="{ on: tab === 'engine' }" @click="tab = 'engine'">ddns-go IPv6 引擎</button>
    </div>

    <div v-if="tab === 'records'" class="card">
      <div class="card-hd">
        <h2>Cloudflare 解析记录</h2>
        <div class="sp" />
        <span class="faint mono tnum">最近检查 {{ syncedAt }}</span>
      </div>
      <div v-for="rec in records" :key="`${rec.recordType}-${rec.host}`" class="hairline-row">
        <span class="tag" :class="rec.recordType === 'AAAA' ? 'info' : 'ok'">{{ rec.recordType }}</span>
        <div class="rec-mid">
          <div class="mono strong-txt">{{ rec.host }}</div>
          <div class="mono faint tnum">{{ rec.value }}</div>
        </div>
        <span class="tag">{{ rec.source }}</span>
        <span class="tag ok pill">{{ rec.inSync ? '一致' : '待同步' }}</span>
      </div>
    </div>

    <div v-else class="card">
      <div class="card-hd"><h2>ddns-go 本机 IPv6 同步配置</h2></div>
      <div class="form-narrow">
        <div class="tile">
          <strong>职责分工</strong>
          <span class="faint">ddns-go 专管本机 eth0 全局 IPv6 AAAA 同步；IPv4 A/TXT 由 Natter 回调写入，互不冲突。</span>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.ddns-wrap {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.rec-mid {
  flex: 1;
  min-width: 0;
}
.strong-txt {
  font-weight: 600;
}
</style>
