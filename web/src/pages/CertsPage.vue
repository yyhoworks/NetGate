<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { getCertStatus, renewCert, type CertStatus } from '../api/client'
import { certScaleRatio } from '../adapters/formatters'
import { useToast } from '../composables/useToast'
import SplitActionButton from '../widgets/SplitActionButton.vue'

const { showToast } = useToast()
const cert = ref<CertStatus | null>(null)

const certOptions = [
  { id: 'check', label: '检查到期与续期', description: '安全检测，近 30 天才触发签发' },
  { id: 'force', label: '强制重新签发', description: '通过 Cloudflare DNS-01 立即重签' }
] as const

async function load() {
  try {
    cert.value = await getCertStatus()
  } catch (err) {
    showToast(err instanceof Error ? err.message : '加载证书状态失败')
  }
}

async function onRenew(force: boolean) {
  try {
    const res = await renewCert(force)
    await load()
    showToast(res.message)
  } catch (err) {
    showToast(err instanceof Error ? err.message : '证书操作失败')
  }
}

onMounted(load)
</script>

<template>
  <div v-if="cert" class="card">
    <div class="card-hd">
      <h2>泛域名 TLS 证书（Caddy 自动托管）</h2>
      <div class="sp" />
      <span class="tag pill" :class="cert.source === 'x509' ? 'ok' : 'info'">
        {{ cert.source === 'x509' ? '真实 x509 解析' : '演示态（待首次签发）' }}
      </span>
      <SplitActionButton
        primary-label="立即续期"
        :options="certOptions"
        @primary="onRenew(false)"
        @select="(id) => onRenew(id === 'force')"
      />
    </div>

    <div class="tile">
      <div class="cert-hd">
        <span class="mono domain-lg">{{ cert.primaryDomain }}</span>
        <span class="tag ok pill tnum">有效 · 剩余 {{ cert.daysRemaining }} 天</span>
      </div>
      <div class="bar-track">
        <div class="bar-fill" :style="{ transform: `scaleX(${certScaleRatio(cert.daysRemaining)})` }" />
      </div>
      <div class="hairline-row">
        <span class="muted">SAN 数量</span>
        <span class="mono tnum">{{ cert.sanCount }} 组泛域名</span>
      </div>
      <div class="hairline-row">
        <span class="muted">签发方式</span>
        <span>{{ cert.issuer }}</span>
      </div>
      <div class="hairline-row">
        <span class="muted">到期时间</span>
        <span class="mono tnum">{{ cert.expiresAt }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.cert-hd {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.domain-lg {
  font-size: 14px;
  font-weight: 600;
}
</style>
