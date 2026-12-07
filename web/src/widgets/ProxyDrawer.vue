<script setup lang="ts">
import { computed, ref, watch } from 'vue'

export interface DrawerPresetOption {
  id: string
  label: string
  defaultName: string
  defaultHost: string
  defaultTarget: string
  mode: 'always' | 'admin' | 'other'
  websocket: boolean
  tlsInsecureSkipVerify: boolean
  summary: string
}

export interface DrawerProxyInitial {
  id: string
  name: string
  host: string
  extraHosts?: string[]
  target: string
  mode: 'always' | 'admin' | 'other'
  preset: string
  websocket: boolean
  tlsInsecureSkipVerify: boolean
  lanOnly: boolean
}

export interface DrawerProxySubmit {
  id?: string
  name: string
  host: string
  extraHosts: string[]
  target: string
  mode: 'always' | 'admin' | 'other'
  preset: string
  websocket: boolean
  tlsInsecureSkipVerify: boolean
  lanOnly: boolean
}

const props = defineProps<{
  open: boolean
  presets: readonly DrawerPresetOption[]
  editing?: DrawerProxyInitial | null
}>()

const emit = defineEmits<{
  close: []
  submit: [payload: DrawerProxySubmit]
}>()

const selectedId = ref('emby')
const name = ref('')
const hostsText = ref('')
const target = ref('')
const mode = ref<'always' | 'admin' | 'other'>('always')
const presetLabel = ref('自定义')
const websocket = ref(true)
const tlsInsecure = ref(false)
const lanOnly = ref(false)

const isEdit = computed(() => Boolean(props.editing?.id))
const activePreset = computed(
  () => props.presets.find((p) => p.id === selectedId.value) ?? props.presets[0]
)

function selectPreset(id: string) {
  selectedId.value = id
  const p = props.presets.find((x) => x.id === id)
  if (!p) return
  name.value = p.defaultName
  hostsText.value = p.defaultHost
  target.value = p.defaultTarget
  mode.value = p.mode
  presetLabel.value = p.label
  websocket.value = p.websocket
  tlsInsecure.value = p.tlsInsecureSkipVerify
  lanOnly.value = false
}

watch(
  () => [props.open, props.editing] as const,
  ([isOpen, editing]) => {
    if (!isOpen) return
    if (editing) {
      name.value = editing.name
      hostsText.value = [editing.host, ...(editing.extraHosts ?? [])].filter(Boolean).join('\n')
      target.value = editing.target
      mode.value = editing.mode
      presetLabel.value = editing.preset || '自定义'
      websocket.value = editing.websocket
      tlsInsecure.value = editing.tlsInsecureSkipVerify
      lanOnly.value = editing.lanOnly
    } else if (props.presets.length > 0) {
      selectPreset(props.presets[0].id)
    }
  }
)

function parseHosts(raw: string): string[] {
  return raw
    .split(/[\s,]+/)
    .map((s) => s.trim().toLowerCase())
    .filter(Boolean)
}

function submitForm() {
  const hosts = parseHosts(hostsText.value)
  if (!name.value.trim() || hosts.length === 0 || !target.value.trim()) return
  emit('submit', {
    id: props.editing?.id,
    name: name.value.trim(),
    host: hosts[0],
    extraHosts: hosts.slice(1),
    target: target.value.trim(),
    mode: mode.value,
    preset: presetLabel.value || activePreset.value?.label || '自定义',
    websocket: websocket.value,
    tlsInsecureSkipVerify: tlsInsecure.value,
    lanOnly: lanOnly.value
  })
}
</script>

<template>
  <div v-if="open" class="drawer-backdrop" @click.self="emit('close')">
    <div class="drawer" role="dialog" aria-modal="true" :aria-label="isEdit ? '编辑反向代理' : '新增反向代理'">
      <div class="drawer-hd">
        <h3>{{ isEdit ? '编辑反向代理' : '新增反向代理' }}</h3>
        <button type="button" class="btn sm subtle" @click="emit('close')">关闭</button>
      </div>

      <div v-if="!isEdit" class="field">
        <label>快捷服务预设（可套用后再微调）</label>
        <div class="preset-grid">
          <button
            v-for="item in presets"
            :key="item.id"
            type="button"
            class="preset-chip"
            :class="{ on: item.id === selectedId }"
            @click="selectPreset(item.id)"
          >
            {{ item.label }}
          </button>
        </div>
      </div>

      <div class="field">
        <label>服务名称</label>
        <input v-model="name" class="inp" placeholder="例如 Emby" />
      </div>
      <div class="field">
        <label>公网域名（支持多域名，每行或空格分隔；第一行为主域名）</label>
        <textarea
          v-model="hostsText"
          rows="3"
          class="inp mono area"
          placeholder="emby.example.com&#10;emby.ipv6.example.com"
        />
      </div>
      <div class="field">
        <label>内网后端地址（支持 http/https 及带路径目标）</label>
        <input v-model="target" class="inp mono" placeholder="http://192.168.1.10:8096" />
      </div>

      <div class="field">
        <label>入口分类</label>
        <div class="tabs">
          <button type="button" :class="{ on: mode === 'always' }" @click="mode = 'always'">常驻服务</button>
          <button type="button" :class="{ on: mode === 'admin' }" @click="mode = 'admin'">管理入口(30m)</button>
          <button type="button" :class="{ on: mode === 'other' }" @click="mode = 'other'">其他备选</button>
        </div>
      </div>

      <div class="checks">
        <label class="chk-row">
          <input v-model="websocket" type="checkbox" />
          <span>启用 WebSocket / SSE 流式反代（<code>flush_interval -1</code>）</span>
        </label>
        <label class="chk-row">
          <input v-model="tlsInsecure" type="checkbox" />
          <span>跳过后端 HTTPS 自签证书校验（PVE / 群晖 / 爱快 HTTPS）</span>
        </label>
        <label class="chk-row">
          <input v-model="lanOnly" type="checkbox" />
          <span><strong>仅局域网访问（LAN Only）</strong>：非私网 IP 一律返回 403</span>
        </label>
      </div>

      <div class="drawer-foot">
        <button type="button" class="btn subtle" @click="emit('close')">取消</button>
        <button type="button" class="btn pri" @click="submitForm">
          {{ isEdit ? '保存并校验 Caddyfile' : '校验并生成 Caddyfile' }}
        </button>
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
  gap: 14px;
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
.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.field label {
  font-size: 12px;
  font-weight: 600;
  color: var(--ink-muted);
}
.area {
  resize: vertical;
  min-height: 68px;
  line-height: 1.5;
}
.preset-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
}
.preset-chip {
  border: 1px solid var(--line);
  background: var(--fill);
  border-radius: 10px;
  padding: 8px 6px;
  font-size: 12px;
  font-weight: 500;
}
.preset-chip.on {
  background: var(--tint-bg);
  border-color: var(--pri);
  color: var(--tint-ink);
  font-weight: 600;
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
