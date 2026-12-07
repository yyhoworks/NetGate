<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  getCertStatus,
  getSettings,
  renewCert,
  saveSettings,
  type CertStatus,
  type SettingsPayload
} from '../api/client'
import { certScaleRatio } from '../adapters/formatters'
import { maskDomain, maskEmail } from '../adapters/privacy'
import { usePrivacyMode } from '../composables/usePrivacyMode'
import { useToast } from '../composables/useToast'
import DomainChipInput from '../widgets/DomainChipInput.vue'
import SplitActionButton from '../widgets/SplitActionButton.vue'

const { showToast } = useToast()
const { privacyMode } = usePrivacyMode()

const cert = ref<CertStatus | null>(null)
const settings = ref<SettingsPayload | null>(null)
const acmeEmail = ref('')
const certDomains = ref<string[]>([])
const lanPortText = ref('443')
const wanPortText = ref('6888')
const extraPorts = ref<number[]>([])
const saving = ref(false)

const certOptions = [
  { id: 'check', label: '检查到期与续期', description: '安全检测，近 30 天才触发签发' },
  { id: 'force', label: '强制重新签发', description: '通过 Cloudflare DNS-01 立即重签' }
] as const

function parsePortList(): number[] {
  const raw = [lanPortText.value, wanPortText.value]
    .map((s) => String(s ?? '').trim())
    .filter(Boolean)
    .map((s) => Number(s))
  const combined = [...raw, ...extraPorts.value]
  return [...new Set(combined.filter((n) => Number.isInteger(n) && n >= 1 && n <= 65535))]
}

const isDirty = computed(() => {
  if (!settings.value) return false
  const origPorts = [...new Set((settings.value.listenPorts ?? []).filter((n) => n >= 1 && n <= 65535))].join(',')
  const curPorts = parsePortList().join(',')
  const origDomains = (settings.value.certDomains ?? []).join(',')
  return (
    acmeEmail.value.trim() !== (settings.value.acmeEmail ?? '').trim() ||
    certDomains.value.join(',') !== origDomains ||
    curPorts !== origPorts
  )
})

const maskedSanLabels = computed(() =>
  certDomains.value.map((d) => maskDomain(d, privacyMode.value))
)

function syncDraftFromSettings(cfg: SettingsPayload) {
  acmeEmail.value = cfg.acmeEmail ?? ''
  certDomains.value = [...(cfg.certDomains ?? [])]
  const ports = cfg.listenPorts ?? []
  lanPortText.value = ports[0] ? String(ports[0]) : ''
  wanPortText.value = ports[1] ? String(ports[1]) : ''
  extraPorts.value = ports.slice(2)
}

async function load() {
  try {
    const [st, cfg] = await Promise.all([getCertStatus(), getSettings()])
    cert.value = st
    settings.value = cfg
    syncDraftFromSettings(cfg)
  } catch (err) {
    showToast(err instanceof Error ? err.message : '加载证书状态失败')
  }
}

function discardDraft() {
  if (settings.value) syncDraftFromSettings(settings.value)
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
  const domains = certDomains.value.map((s) => s.trim().toLowerCase()).filter(Boolean)
  const ports = parsePortList()
  if (domains.length === 0 || ports.length === 0) {
    showToast('请至少填写 1 个覆盖域名和 1 个有效 HTTPS 端口（1–65535）')
    return
  }
  saving.value = true
  try {
    const saved = await saveSettings({
      ...settings.value,
      acmeEmail: acmeEmail.value.trim(),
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
  <div class="bento-row">
    <!-- Left (span-6): Read-Only Certificate Health & Lifecycle Card -->
    <div v-if="cert" class="card span-6">
      <div class="card-hd">
        <h2>泛域名 TLS 证书状态</h2>
        <span class="layer-pill readonly">只读监控</span>
        <div class="sp" />
        <span class="tag pill" :class="cert.source === 'x509' ? 'ok' : 'info'">
          {{ cert.source === 'x509' ? '真实 x509 解析' : 'Caddy ACME 托管' }}
        </span>
      </div>

      <div class="tile">
        <div class="cert-hd">
          <span class="mono domain-lg trunc">{{ maskDomain(cert.primaryDomain, privacyMode) }}</span>
          <span class="tag ok pill tnum">有效 · 剩余 {{ cert.daysRemaining }} 天</span>
        </div>
        <div class="bar-track">
          <div class="bar-fill" :style="{ transform: `scaleX(${certScaleRatio(cert.daysRemaining)})` }" />
        </div>
        <div class="cert-sub faint">
          <span>近 30 天内自动通过 DNS-01 续签</span>
          <span class="mono tnum">到期 {{ cert.expiresAt }}</span>
        </div>
      </div>

      <div>
        <div class="hairline-row">
          <span class="muted">覆盖泛域名数</span>
          <span class="mono tnum">{{ cert.sanCount }} 组 SAN</span>
        </div>
        <div class="hairline-row">
          <span class="muted">签发方式</span>
          <span>{{ cert.issuer }}</span>
        </div>
        <div class="hairline-row">
          <span class="muted">当前监听端口</span>
          <span class="mono tnum">
            {{ (settings?.listenPorts ?? [443, 6888]).map((p) => `:${p}`).join(' · ') }}
          </span>
        </div>
      </div>

      <div v-if="settings?.certDomains?.length" class="san-chips">
        <span v-for="d in settings.certDomains" :key="d" class="tag mono">
          {{ maskDomain(d, privacyMode) }}
        </span>
      </div>

      <div class="card-foot">
        <span>Caddy ACME DNS-01 自动托管</span>
        <SplitActionButton
          primary-label="立即续期"
          :options="certOptions"
          @primary="onRenew(false)"
          @select="(id) => onRenew(id === 'force')"
        />
      </div>
    </div>

    <!-- Right (span-6): Editable ACME & HTTPS Ports Card -->
    <div v-if="settings" class="card span-6">
      <div class="card-hd">
        <h2>ACME 证书与 HTTPS 入口配置</h2>
        <span class="layer-pill editable">右侧可编辑</span>
      </div>

      <label class="field">
        <span class="field-lbl">
          <span>ACME 证书申请邮箱</span>
          <span class="field-hint">Let's Encrypt 到期提醒用</span>
        </span>
        <input
          v-if="privacyMode"
          :value="maskEmail(acmeEmail, true)"
          readonly
          class="inp mono"
          title="关闭顶栏「隐藏隐私」后可编辑明文邮箱"
        />
        <input
          v-else
          v-model="acmeEmail"
          class="inp mono"
          placeholder="admin@example.com"
        />
      </label>

      <div class="field">
        <div class="field-lbl">
          <span>泛域名 / SAN 列表（回车添加标签）</span>
          <span class="field-hint">{{ certDomains.length }} 组域名</span>
        </div>
        <DomainChipInput
          v-model="certDomains"
          :readonly="privacyMode"
          :display-labels="maskedSanLabels"
          placeholder="*.example.com"
        />
      </div>

      <div class="two-col">
        <label class="field">
          <span class="field-lbl"><span>主 HTTPS 端口</span><span class="field-hint">默认 443</span></span>
          <input v-model="lanPortText" inputmode="numeric" class="inp mono tnum" placeholder="443" />
        </label>
        <label class="field">
          <span class="field-lbl"><span>第二 HTTPS 端口（留空仅单端口）</span><span class="field-hint">默认 6888</span></span>
          <input v-model="wanPortText" inputmode="numeric" class="inp mono tnum" placeholder="留空表示不开启" />
        </label>
      </div>
      <div v-if="extraPorts.length > 0" class="faint mono tnum">
        已保留其余自定义监听端口：{{ extraPorts.map((p) => `:${p}`).join(' · ') }}
      </div>

      <div class="card-foot">
        <span v-if="isDirty" class="tag warn pill">有未保存更改</span>
        <span v-else class="tag ok pill">已与 Caddyfile 同步</span>
        <div class="foot-acts">
          <button v-if="isDirty" type="button" class="btn sm subtle" @click="discardDraft">还原</button>
          <button
            type="button"
            class="btn sm pri"
            :disabled="!isDirty || saving"
            @click="onSaveCertConfig"
          >
            {{ saving ? '保存中...' : '保存并校验 Caddyfile' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.cert-hd {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}
.domain-lg {
  font-size: 16px;
  font-weight: 700;
}
.cert-sub {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  font-size: 12px;
}
.san-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.two-col {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.field-lbl {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 12px;
  font-weight: 600;
  color: var(--ink-muted);
}
.field-hint {
  font-size: 11.5px;
  font-weight: 400;
  color: var(--ink-faint);
}
.foot-acts {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}
@media (max-width: 640px) {
  .two-col {
    grid-template-columns: 1fr;
  }
}
</style>
