<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import DomainChipInput from './DomainChipInput.vue'

export interface TunnelModalInitial {
  id: string
  name: string
  protocol: 'TCP' | 'UDP'
  lanPort: number
  forwardTarget: string
  enabled: boolean
  stunServer: string
  dnsARecords: string[]
  dnsTxtRecords: string[]
  webhookEnabled: boolean
  telegramEnabled: boolean
  notifyTemplate?: string
}

export interface TunnelModalSubmit {
  id?: string
  name: string
  protocol: 'TCP' | 'UDP'
  lanPort: number
  forwardTarget: string
  enabled: boolean
  stunServer: string
  dnsARecords: string[]
  dnsTxtRecords: string[]
  webhookEnabled: boolean
  telegramEnabled: boolean
  notifyTemplate: string
}

const props = defineProps<{
  open: boolean
  editing?: TunnelModalInitial | null
  privacyMode?: boolean
}>()

const emit = defineEmits<{
  close: []
  submit: [payload: TunnelModalSubmit]
}>()

const name = ref('')
const protocol = ref<'TCP' | 'UDP'>('TCP')
const lanPort = ref(18888)
const forwardTarget = ref('192.168.1.12:6888')
const stunServer = ref('stun.miwifi.com')
const dnsARecords = ref<string[]>([])
const dnsTxtRecords = ref<string[]>([])
const webhookEnabled = ref(false)
const telegramEnabled = ref(true)
const notifyTemplate = ref('')
const enabled = ref(false)

const isEdit = computed(() => Boolean(props.editing?.id))

watch(
  () => [props.open, props.editing] as const,
  ([isOpen, editing]) => {
    if (!isOpen) return
    if (editing) {
      name.value = editing.name
      protocol.value = editing.protocol
      lanPort.value = editing.lanPort
      forwardTarget.value = editing.forwardTarget
      stunServer.value = editing.stunServer || 'stun.miwifi.com'
      dnsARecords.value = [...(editing.dnsARecords ?? [])]
      dnsTxtRecords.value = [...(editing.dnsTxtRecords ?? [])]
      webhookEnabled.value = editing.webhookEnabled
      telegramEnabled.value = editing.telegramEnabled
      notifyTemplate.value = editing.notifyTemplate ?? ''
      enabled.value = editing.enabled
    } else {
      name.value = ''
      protocol.value = 'TCP'
      lanPort.value = 18888
      forwardTarget.value = '192.168.1.12:6888'
      stunServer.value = 'stun.miwifi.com'
      dnsARecords.value = []
      dnsTxtRecords.value = []
      webhookEnabled.value = false
      telegramEnabled.value = true
      notifyTemplate.value = ''
      enabled.value = false
    }
  }
)

function onKeydown(e: KeyboardEvent) {
  if (props.open && e.key === 'Escape') emit('close')
}
onMounted(() => document.addEventListener('keydown', onKeydown))
onBeforeUnmount(() => document.removeEventListener('keydown', onKeydown))

function submitForm() {
  if (!name.value.trim() || !forwardTarget.value.trim() || lanPort.value < 1 || lanPort.value > 65535) return
  emit('submit', {
    id: props.editing?.id,
    name: name.value.trim(),
    protocol: protocol.value,
    lanPort: Number(lanPort.value),
    forwardTarget: forwardTarget.value.trim(),
    enabled: enabled.value,
    stunServer: stunServer.value.trim() || 'stun.miwifi.com',
    dnsARecords: dnsARecords.value.map((s) => s.trim().toLowerCase()).filter(Boolean),
    dnsTxtRecords: dnsTxtRecords.value.map((s) => s.trim().toLowerCase()).filter(Boolean),
    webhookEnabled: webhookEnabled.value,
    telegramEnabled: telegramEnabled.value,
    notifyTemplate: notifyTemplate.value.trim()
  })
}
</script>

<template>
  <div v-if="open" class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-dialog" role="dialog" aria-modal="true" :aria-label="isEdit ? '编辑打洞通道' : '新增打洞通道'">
      <div class="modal-hd">
        <h3>
          <span>{{ isEdit ? `编辑 STUN 打洞通道 · ${name || editing?.name}` : '新增 STUN 打洞通道' }}</span>
          <span class="layer-pill editable">Natter 保活配置</span>
        </h3>
        <button type="button" class="btn sm subtle" @click="emit('close')">关闭</button>
      </div>

      <div v-if="privacyMode" class="modal-body">
        <div class="tile">
          <strong>当前处于隐私脱敏截图模式</strong>
          <span class="faint">为避免暴露内网 DNAT 目标、A/TXT 域名与通知模板，请先关闭顶栏「隐私已隐藏」后再编辑通道。</span>
        </div>
      </div>

      <div v-else class="modal-body">
        <div class="three-col">
          <label class="field">
            <span class="field-lbl">通道名称</span>
            <input v-model="name" class="inp" placeholder="例如 Web 入口 / WG 回家" />
          </label>
          <div class="field">
            <span class="field-lbl">协议类型</span>
            <div class="tabs proto-tabs">
              <button type="button" :class="{ on: protocol === 'TCP' }" @click="protocol = 'TCP'">TCP</button>
              <button type="button" :class="{ on: protocol === 'UDP' }" @click="protocol = 'UDP'">UDP</button>
            </div>
          </div>
          <label class="field">
            <span class="field-lbl">固定内网打洞口</span>
            <input v-model.number="lanPort" type="number" min="1" max="65535" class="inp mono tnum" />
          </label>
        </div>

        <div class="two-col">
          <label class="field">
            <span class="field-lbl">爱快静态 DNAT 目标（IP:端口）</span>
            <input v-model="forwardTarget" class="inp mono" placeholder="192.168.1.12:6888" />
          </label>
          <label class="field">
            <span class="field-lbl">STUN 服务器</span>
            <input v-model="stunServer" class="inp mono" placeholder="stun.miwifi.com" />
          </label>
        </div>

        <div class="two-col">
          <div class="field">
            <span class="field-lbl">同步 Cloudflare A 记录（可选）</span>
            <DomainChipInput v-model="dnsARecords" aria-label="同步 Cloudflare A 记录" placeholder="*.ipv4.example.com" />
          </div>
          <div class="field">
            <span class="field-lbl">同步 Cloudflare TXT 端口（可选）</span>
            <DomainChipInput v-model="dnsTxtRecords" aria-label="同步 Cloudflare TXT 端口" placeholder="wg-gohome.example.com" />
          </div>
        </div>

        <div class="opt-list">
          <div class="opt-row">
            <div>
              <div class="opt-title">启用此打洞通道</div>
              <div class="opt-sub">开启后纳入 Natter 守护保活与端口变更联动</div>
            </div>
            <button type="button" class="sw" :class="{ on: enabled }" role="switch" :aria-checked="enabled" aria-label="启用此打洞通道" @click="enabled = !enabled" />
          </div>
          <div class="opt-row">
            <div>
              <div class="opt-title">触发跳板机 Webhook 回调</div>
              <div class="opt-sub">支持模板变量 <code class="mono">#{ip}</code> / <code class="mono">#{port}</code> / <code class="mono">#{ipAddr}</code></div>
            </div>
            <button type="button" class="sw" :class="{ on: webhookEnabled }" role="switch" :aria-checked="webhookEnabled" aria-label="触发跳板机 Webhook 回调" @click="webhookEnabled = !webhookEnabled" />
          </div>
          <div class="opt-row">
            <div>
              <div class="opt-title">推送 Telegram 通知</div>
              <div class="opt-sub">端口变更后自动发送到系统设置中的 Telegram Chat</div>
            </div>
            <button type="button" class="sw" :class="{ on: telegramEnabled }" role="switch" :aria-checked="telegramEnabled" aria-label="推送 Telegram 通知" @click="telegramEnabled = !telegramEnabled" />
          </div>
        </div>

        <label class="field">
          <span class="field-lbl">自定义通知文案（可选）</span>
          <input v-model="notifyTemplate" class="inp" placeholder="留空则使用默认格式，可含 #{ip} / #{port} / #{ipAddr}" />
        </label>
      </div>

      <div class="modal-foot">
        <span class="faint foot-tip">修改 DNS 联动后自动同步至动态域名页</span>
        <div class="modal-acts">
          <button type="button" class="btn subtle" @click="emit('close')">取消</button>
          <button v-if="!privacyMode" type="button" class="btn pri" @click="submitForm">保存通道</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.three-col {
  display: grid;
  grid-template-columns: 1.3fr 0.9fr 1fr;
  gap: 12px;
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
  font-size: 12px;
  font-weight: 600;
  color: var(--ink-muted);
}
.proto-tabs {
  align-self: flex-start;
}
.foot-tip {
  font-size: 12px;
}
@media (max-width: 640px) {
  .three-col,
  .two-col {
    grid-template-columns: 1fr;
  }
}
</style>
