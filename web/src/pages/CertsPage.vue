<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { getCertStatus, type CertStatus } from '../api/client'
import { certScaleRatio } from '../adapters/formatters'
import { useToast } from '../composables/useToast'

const { showToast } = useToast()
const cert = ref<CertStatus | null>(null)

onMounted(async () => {
  try {
    cert.value = await getCertStatus()
  } catch (err) {
    showToast(err instanceof Error ? err.message : '加载证书状态失败')
  }
})
</script>

<template>
  <div v-if="cert" class="card">
    <div class="card-hd">
      <h2>泛域名 TLS 证书（Caddy 自动托管）</h2>
      <div class="sp" />
      <button type="button" class="btn sm pri" @click="showToast(`证书剩余 ${cert.daysRemaining} 天，状态健康`)">
        立即检查续期
      </button>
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
