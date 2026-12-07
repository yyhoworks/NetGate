<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import DomainChipInput from './DomainChipInput.vue'

export interface ModalPresetOption {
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

export interface ProxyModalInitial {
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

export interface ProxyModalSubmit {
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
  presets: readonly ModalPresetOption[]
  editing?: ProxyModalInitial | null
  privacyMode?: boolean
}>()

const emit = defineEmits<{
  close: []
  submit: [payload: ProxyModalSubmit]
}>()

const selectedId = ref('emby')
const name = ref('')
const hosts = ref<string[]>([])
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
  hosts.value = p.defaultHost ? [p.defaultHost] : []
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
      hosts.value = [editing.host, ...(editing.extraHosts ?? [])].filter(Boolean)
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

function onKeydown(e: KeyboardEvent) {
  if (props.open && e.key === 'Escape') emit('close')
}
onMounted(() => document.addEventListener('keydown', onKeydown))
onBeforeUnmount(() => document.removeEventListener('keydown', onKeydown))

function submitForm() {
  const cleanHosts = hosts.value.map((s) => s.trim().toLowerCase()).filter(Boolean)
  if (!name.value.trim() || cleanHosts.length === 0 || !target.value.trim()) return
  emit('submit', {
    id: props.editing?.id,
    name: name.value.trim(),
    host: cleanHosts[0],
    extraHosts: cleanHosts.slice(1),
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
  <div v-if="open" class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-dialog" role="dialog" aria-modal="true" :aria-label="isEdit ? '编辑反向代理' : '新增反向代理'">
      <div class="modal-hd">
        <h3>
          <span>{{ isEdit ? `编辑反向代理 · ${name || editing?.name}` : '新增反向代理' }}</span>
          <span class="layer-pill editable">校验后原子重载 Caddy</span>
        </h3>
        <button type="button" class="btn sm subtle" @click="emit('close')">关闭</button>
      </div>

      <div v-if="privacyMode" class="modal-body">
        <div class="tile">
          <strong>当前处于隐私脱敏截图模式</strong>
          <span class="faint">为避免在编辑框中暴露明文域名与内网地址，请先点击顶栏「隐私已隐藏」恢复明文后再进行新增或修改。</span>
        </div>
      </div>

      <div v-else class="modal-body">
        <div v-if="!isEdit" class="field">
          <div class="field-lbl">
            <span>快捷服务预设</span>
            <span class="field-hint">套用后再按需微调</span>
          </div>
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

        <div class="two-col">
          <label class="field">
            <span class="field-lbl">服务名称</span>
            <input v-model="name" class="inp" placeholder="例如 Emby / PVE" />
          </label>
          <label class="field">
            <span class="field-lbl">内网后端地址</span>
            <input v-model="target" class="inp mono" placeholder="http://192.168.1.10:8096" />
          </label>
        </div>

        <div class="field">
          <div class="field-lbl">
            <span>公网域名（回车添加标签；第一个为主域名）</span>
            <span class="field-hint">{{ hosts.length }} 个绑定域名</span>
          </div>
          <DomainChipInput
            v-model="hosts"
            primary-badge
            aria-label="公网域名列表"
            placeholder="输入域名如 emby.example.com 按回车"
          />
        </div>

        <div class="field">
          <div class="field-lbl">
            <span>入口分类</span>
            <span class="field-hint">决定在仪表盘快捷区的展示位置</span>
          </div>
          <div class="tabs mode-tabs">
            <button type="button" :class="{ on: mode === 'always' }" @click="mode = 'always'">常驻服务</button>
            <button type="button" :class="{ on: mode === 'admin' }" @click="mode = 'admin'">管理入口 (30m)</button>
            <button type="button" :class="{ on: mode === 'other' }" @click="mode = 'other'">其他备选</button>
          </div>
        </div>

        <div class="opt-list">
          <div class="opt-row">
            <div>
              <div class="opt-title">启用 WebSocket / SSE 流式反代</div>
              <div class="opt-sub">自动注入 <code class="mono">flush_interval -1</code>，适配流媒体与终端</div>
            </div>
            <button
              type="button"
              class="sw"
              :class="{ on: websocket }"
              role="switch"
              :aria-checked="websocket"
              aria-label="启用 WebSocket / SSE 流式反代"
              @click="websocket = !websocket"
            />
          </div>
          <div class="opt-row">
            <div>
              <div class="opt-title">跳过后端 HTTPS 自签证书校验</div>
              <div class="opt-sub">适用于 PVE、群晖 DSM、爱快等内网 HTTPS 后端</div>
            </div>
            <button
              type="button"
              class="sw"
              :class="{ on: tlsInsecure }"
              role="switch"
              :aria-checked="tlsInsecure"
              aria-label="跳过后端 HTTPS 自签证书校验"
              @click="tlsInsecure = !tlsInsecure"
            />
          </div>
          <div class="opt-row">
            <div>
              <div class="opt-title">仅局域网访问（LAN Only · 403）</div>
              <div class="opt-sub">非私网来源 IP 访问时由 Caddy 直接返回 403 拒绝</div>
            </div>
            <button
              type="button"
              class="sw"
              :class="{ on: lanOnly }"
              role="switch"
              :aria-checked="lanOnly"
              aria-label="仅局域网访问（LAN Only）"
              @click="lanOnly = !lanOnly"
            />
          </div>
        </div>
      </div>

      <div class="modal-foot">
        <span class="faint foot-tip">按 Esc 快速关闭</span>
        <div class="modal-acts">
          <button type="button" class="btn subtle" @click="emit('close')">取消</button>
          <button v-if="!privacyMode" type="button" class="btn pri" @click="submitForm">
            {{ isEdit ? '保存并校验 Caddyfile' : '校验并生成 Caddyfile' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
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
.preset-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 8px;
}
.preset-chip {
  border: 1px solid var(--line);
  background: var(--fill);
  border-radius: 10px;
  padding: 7px 6px;
  font-size: 12px;
  font-weight: 500;
}
.preset-chip:hover {
  background: var(--fill2);
}
.preset-chip.on {
  background: var(--tint-bg);
  color: var(--tint-ink);
  border-color: var(--pri);
  font-weight: 600;
}
.mode-tabs {
  align-self: flex-start;
}
.foot-tip {
  font-size: 12px;
}
@media (max-width: 640px) {
  .two-col,
  .preset-grid {
    grid-template-columns: 1fr 1fr;
  }
}
</style>
