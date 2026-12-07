<script setup lang="ts">
import { onMounted, ref } from 'vue'
import {
  listDdnsRecords,
  previewDdnsConfig,
  syncDdns,
  type ConfigPreview,
  type DdnsRecord
} from '../api/client'
import { useToast } from '../composables/useToast'

const { showToast } = useToast()
const tab = ref<'records' | 'engine'>('records')
const syncedAt = ref('--:--')
const localIpv6 = ref('')
const records = ref<DdnsRecord[]>([])
const preview = ref<ConfigPreview | null>(null)

async function load() {
  try {
    const res = await listDdnsRecords()
    syncedAt.value = res.syncedAt
    localIpv6.value = res.localIpv6
    records.value = res.items
  } catch (err) {
    showToast(err instanceof Error ? err.message : '加载 DDNS 记录失败')
  }
}

async function onSync(mode: 'sync' | 'diff') {
  try {
    const res = await syncDdns(mode)
    await load()
    showToast(res.message)
  } catch (err) {
    showToast(err instanceof Error ? err.message : '同步失败')
  }
}

async function openPreview() {
  try {
    preview.value = await previewDdnsConfig()
  } catch (err) {
    showToast(err instanceof Error ? err.message : '加载配置预览失败')
  }
}

onMounted(load)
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
        <button type="button" class="btn sm subtle" @click="onSync('diff')">仅对比</button>
        <button type="button" class="btn sm pri" @click="onSync('sync')">立即同步</button>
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
      <div class="card-hd">
        <h2>ddns-go 本机 IPv6 同步配置</h2>
        <div class="sp" />
        <button type="button" class="btn sm subtle" @click="openPreview">查看脱敏 ddns-go.yaml</button>
      </div>
      <div class="form-narrow">
        <div class="tile">
          <strong>当前探测到的全局 IPv6</strong>
          <code class="mono tnum">{{ localIpv6 }}</code>
          <span class="faint">ddns-go 专管本机 eth0 全局 IPv6 AAAA；IPv4 A/TXT 由 Natter 回调写入，互不重叠。</span>
        </div>
      </div>
    </div>

    <div v-if="preview" class="preview-backdrop" @click.self="preview = null">
      <div class="preview-modal" role="dialog" aria-modal="true">
        <div class="card-hd">
          <h2>已生成 ddns-go.yaml（凭据已自动脱敏）</h2>
          <div class="sp" />
          <button type="button" class="btn sm subtle" @click="preview = null">关闭</button>
        </div>
        <pre class="preview-code mono">{{ preview.content }}</pre>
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
.preview-backdrop {
  position: fixed;
  inset: 0;
  background: var(--backdrop);
  z-index: 45;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}
.preview-modal {
  width: 100%;
  max-width: 660px;
  max-height: 82vh;
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: var(--r-modal);
  box-shadow: var(--shadow-pop);
  padding: 18px 20px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.preview-code {
  margin: 0;
  background: var(--fill);
  border-radius: var(--r-tile);
  padding: 14px;
  overflow: auto;
  font-size: 12px;
  line-height: 1.5;
}
</style>
