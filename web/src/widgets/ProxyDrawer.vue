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

export interface DrawerProxySubmit {
  name: string
  host: string
  target: string
  mode: 'always' | 'admin' | 'other'
  preset: string
  websocket: boolean
  tlsInsecureSkipVerify: boolean
}

const props = defineProps<{
  open: boolean
  presets: readonly DrawerPresetOption[]
}>()

const emit = defineEmits<{
  close: []
  submit: [payload: DrawerProxySubmit]
}>()

const selectedId = ref('emby')
const name = ref('')
const host = ref('')
const target = ref('')
const mode = ref<'always' | 'admin' | 'other'>('always')
const websocket = ref(true)
const tlsInsecure = ref(false)

const activePreset = computed(
  () => props.presets.find((p) => p.id === selectedId.value) ?? props.presets[0]
)

function selectPreset(id: string) {
  selectedId.value = id
  const p = props.presets.find((x) => x.id === id)
  if (!p) return
  name.value = p.defaultName
  host.value = p.defaultHost
  target.value = p.defaultTarget
  mode.value = p.mode
  websocket.value = p.websocket
  tlsInsecure.value = p.tlsInsecureSkipVerify
}

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen && props.presets.length > 0) selectPreset(props.presets[0].id)
  }
)

function submitForm() {
  if (!name.value.trim() || !host.value.trim() || !target.value.trim()) return
  emit('submit', {
    name: name.value.trim(),
    host: host.value.trim(),
    target: target.value.trim(),
    mode: mode.value,
    preset: activePreset.value?.label || '自定义',
    websocket: websocket.value,
    tlsInsecureSkipVerify: tlsInsecure.value
  })
}
</script>

<template>
  <div v-if="open" class="drawer-backdrop" @click.self="emit('close')">
    <div class="drawer" role="dialog" aria-modal="true" aria-label="新增反向代理">
      <div class="drawer-hd">
        <h3>新增反向代理</h3>
        <button type="button" class="btn sm subtle" @click="emit('close')">关闭</button>
      </div>

      <div class="field">
        <label>1. 选择服务预设</label>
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
        <label>公网域名</label>
        <input v-model="host" class="inp mono" placeholder="emby.example.com" />
      </div>
      <div class="field">
        <label>内网后端地址</label>
        <input v-model="target" class="inp mono" placeholder="http://192.168.1.10:8096" />
      </div>

      <div class="tile">
        <div class="preset-head">
          <strong>预设自动注入项</strong>
          <span class="tag info">{{ activePreset?.label }}</span>
        </div>
        <div class="faint">{{ activePreset?.summary }}</div>
      </div>

      <div class="drawer-foot">
        <button type="button" class="btn subtle" @click="emit('close')">取消</button>
        <button type="button" class="btn pri" @click="submitForm">校验并热重载</button>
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
  max-width: 460px;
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
.preset-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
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
