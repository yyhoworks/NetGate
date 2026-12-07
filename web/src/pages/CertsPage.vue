<script setup lang="ts">
import { onMounted, ref } from 'vue'
import {
  getCertStatus,
  getSettings,
  renewCert,
  saveSettings,
  type CertStatus,
  type SettingsPayload
} from '../api/client'
import { certScaleRatio } from '../adapters/formatters'
import { useToast } from '../composables/useToast'
import SplitActionButton from '../widgets/SplitActionButton.vue'

const { showToast } = useToast()
const cert = ref<CertStatus | null>(null)
const settings = ref<SettingsPayload | null>(null)
const certDomainsText = ref('')
const portsText = ref('443, 6888')
const saving = ref(false)

const certOptions = [
  { id: 'check', label: '检查到期与续期', description: '安全检测，近 30 天才触发签发' },
  { id: 'force', label: '强制重新签发', description: '通过 Cloudflare DNS-01 立即重签' }
] as const

async function load() {
  try {
    const [st, cfg] = await Promise.all([getCertStatus(), getSettings()])
    cert.value = st
    settings.value = cfg
    certDomainsText.value = (cfg.certDomains ?? []).join('\n')
    portsText.value = (cfg.listenPorts ?? [443, 6888]).join(', ')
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

async function onSaveCertConfig() {
  if (!settings.value) return
  const domains = certDomainsText.value
    .split(/[\s,]+/)
    .map((s) => s.trim().toLowerCase())
    .filter(Boolean)
  const ports = portsText.value
    .split(/[\s,]+/)
    .map((s) => Number(s.trim()))
    .filter((n) => Number.isInteger(n) && n >= 1 && n <= 65535)
  if (domains.length === 0 || ports.length === 0) {
    showToast('请至少填写 1 个覆盖域名和 1 个有效 HTTPS 端口')
    return
  }
  saving.value = true
  try {
    const saved = await saveSettings({
      ...settings.value,
      certDomains: domains,
      listenPorts: ports,
      cloudflareToken: '',
      telegramBotToken: ''
    })
    settings.value = saved
    await load()
    showToast('证书域名、ACME 邮箱与入口端口已保存并重新校验 Caddyfile')
  } catch (err) {
    showToast(err instanceof Error ? err.message : '保存证书配置失败')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="cert-wrap">
    <div v-if="cert" class="card">
      <div class="card-hd">
        <h2>泛域名 TLS 证书（Caddy ACME DNS-01 自动托管）</h2>
        <div class="sp" />
        <span class="tag pill" :class="cert.source === 'x509' ? 'ok' : 'info'">
          {{ cert.source === 'x509' ? '真实 x509 解析' : '待首次签发' }}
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
          <span class="muted">覆盖泛域名数</span>
          <span class="mono tnum">{{ cert.sanCount }} 组</span>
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

    <div v-if="settings" class="card">
      <div class="card-hd">
        <h2>ACME 证书与 HTTPS 入口配置</h2>
        <div class="sp" />
        <button type="button" class="btn sm pri" :disabled="saving" @click="onSaveCertConfig">
          {{ saving ? '保存中...' : '保存并校验 Caddyfile' }}
        </button>
      </div>
      <div class="form-narrow">
        <label class="field">
          <span>ACME 证书申请邮箱（Let's Encrypt 到期提醒用）</span>
          <input v-model="settings.acmeEmail" class="inp mono" placeholder="admin@example.com" />
        </label>
        <label class="field">
          <span>泛域名 / SAN 列表（每行一个，Caddy 自动通过 Cloudflare DNS-01 申请）</span>
          <textarea
            v-model="certDomainsText"
            rows="3"
            class="inp mono area"
            placeholder="*.example.com&#10;*.ipv6.example.com&#10;*.ipv4.example.com"
          />
        </label>
        <label class="field">
          <span>HTTPS 监听端口（逗号分隔；默认 443 内网免端口 + 6888 外网打洞/IPv6）</span>
          <input v-model="portsText" class="inp mono" placeholder="443, 6888" />
        </label>
      </div>
    </div>
  </div>
</template>

<style scoped>
.cert-wrap {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.cert-hd {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.domain-lg {
  font-size: 14px;
  font-weight: 600;
}
.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 12px;
  font-weight: 600;
  color: var(--ink-muted);
}
.area {
  resize: vertical;
  min-height: 70px;
  line-height: 1.5;
}
</style>
