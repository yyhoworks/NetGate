<script setup lang="ts">
import { computed, ref, watch } from 'vue'

export interface DrawerTunnelInitial {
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

export interface DrawerTunnelSubmit {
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
  editing?: DrawerTunnelInitial | null
}>()

const emit = defineEmits<{
  close: []
  submit: [payload: DrawerTunnelSubmit]
}>()

const name = ref('')
const protocol = ref<'TCP' | 'UDP'>('TCP')
const lanPort = ref(18888)
const forwardTarget = ref('192.168.1.12:6888')
const stunServer = ref('stun.miwifi.com')
const dnsAText = ref('')
const dnsTxtText = ref('')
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
      dnsAText.value = (editing.dnsARecords ?? []).join('\n')
      dnsTxtText.value = (editing.dnsTxtRecords ?? []).join('\n')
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
      dnsAText.value = ''
      dnsTxtText.value = ''
      webhookEnabled.value = false
      telegramEnabled.value = true
      notifyTemplate.value = ''
      enabled.value = false
    }
  }
)

function parseList(raw: string): string[] {
  return raw
    .split(/[\s,]+/)
    .map((s) => s.trim().toLowerCase())
    .filter(Boolean)
}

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
    dnsARecords: parseList(dnsAText.value),
    dnsTxtRecords: parseList(dnsTxtText.value),
    webhookEnabled: webhookEnabled.value,
    telegramEnabled: telegramEnabled.value,
    notifyTemplate: notifyTemplate.value.trim()
  })
}
</script>

<template>
  <div v-if="open" class="drawer-backdrop" @click.self="emit('close')">
    <div class="drawer" role="dialog" aria-modal="true" :aria-label="isEdit ? '编辑打洞通道' : '新增打洞通道'">
      <div class="drawer-hd">
        <h3>{{ isEdit ? '编辑 STUN 打洞通道' : '新增 STUN 打洞通道' }}</h3>
        <button type="button" class="btn sm subtle" @click="emit('close')">关闭</button>
      </div>

      <label class="field">
        <span>通道名称</span>
        <input v-model="name" class="inp" placeholder="例如 Web 反代入口 / WG 回家" />
      </label>

      <div class="two-col">
        <div class="field">
          <span class="lbl">协议类型</span>
          <div class="tabs">
            <button type="button" :class="{ on: protocol === 'TCP' }" @click="protocol = 'TCP'">TCP</button>
            <button type="button" :class="{ on: protocol === 'UDP' }" @click="protocol = 'UDP'">UDP</button>
          </div>
        </div>
        <label class="field">
          <span>固定内网打洞口</span>
          <input v-model.number="lanPort" type="number" min="1" max="65535" class="inp mono tnum" />
        </label>
      </div>

      <label class="field">
        <span>爱快静态 DNAT 直通目标（IP:端口）</span>
        <input v-model="forwardTarget" class="inp mono" placeholder="192.168.1.12:6888" />
      </label>

      <label class="field">
        <span>STUN 服务器</span>
        <input v-model="stunServer" class="inp mono" placeholder="stun.miwifi.com 或 stun.chat.bilibili.com" />
      </label>

      <label class="field">
        <span>同步 Cloudflare A 记录域名（可选，每行一个，如 *.example.com）</span>
        <textarea v-model="dnsAText" rows="2" class="inp mono area" placeholder="*.example.com&#10;*.ipv4.example.com" />
      </label>

      <label class="field">
        <span>同步 Cloudflare TXT 记录域名（可选，写入 IP:端口，如 ss-gohome.example.com）</span>
        <textarea v-model="dnsTxtText" rows="2" class="inp mono area" placeholder="*.ipv4.example.com" />
      </label>

      <div class="checks">
        <label class="chk-row">
          <input v-model="webhookEnabled" type="checkbox" />
          <span>端口变更时触发全局跳板机 Webhook（支持 <code>#{ip}</code> / <code>#{port}</code>）</span>
        </label>
        <label class="chk-row">
          <input v-model="telegramEnabled" type="checkbox" />
          <span>端口变更时发送 Telegram 通知</span>
        </label>
        <label class="chk-row">
          <input v-model="enabled" type="checkbox" />
          <span>启用此通道记录</span>
        </label>
      </div>

      <label class="field">
        <span>自定义通知文案（可选，支持 <code>#{ip}</code> / <code>#{port}</code> / <code>#{ipAddr}</code>）</span>
        <input v-model="notifyTemplate" class="inp" placeholder="留空则使用默认格式" />
      </label>

      <div class="drawer-foot">
        <button type="button" class="btn subtle" @click="emit('close')">取消</button>
        <button type="button" class="btn pri" @click="submitForm">保存通道</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.drawer-backdrop {
  position: fixed;
  inset: 0;
  background: var(--backdrop);
  z-index: 40;
  display: flex;
  justify-content: flex-end;
}
.drawer {
  width: 100%;
  max-width: 480px;
  background: var(--card);
  border-left: 1px solid var(--line);
  box-shadow: var(--shadow-pop);
  padding: 20px 22px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  overflow-y: auto;
}
.drawer-hd {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.drawer-hd h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
}
.two-col {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}
.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 12px;
  font-weight: 600;
  color: var(--ink-muted);
}
.lbl {
  font-size: 12px;
  font-weight: 600;
  color: var(--ink-muted);
}
.area {
  resize: vertical;
  min-height: 52px;
  line-height: 1.45;
}
.checks {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px 12px;
  background: var(--fill);
  border-radius: var(--r-tile);
}
.chk-row {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12.5px;
  color: var(--ink);
  cursor: pointer;
}
.drawer-foot {
  margin-top: auto;
  padding-top: 10px;
  border-top: 1px solid var(--line);
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>
