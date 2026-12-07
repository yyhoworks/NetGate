<script setup lang="ts">
import { ref, watch } from 'vue'

export interface DrawerTunnelSubmit {
  name: string
  protocol: 'TCP' | 'UDP'
  lanPort: number
  forwardTarget: string
  enabled: boolean
  syncTargets: string[]
}

const props = defineProps<{
  open: boolean
}>()

const emit = defineEmits<{
  close: []
  submit: [payload: DrawerTunnelSubmit]
}>()

const name = ref('')
const protocol = ref<'TCP' | 'UDP'>('TCP')
const lanPort = ref(18888)
const forwardTarget = ref('192.168.1.12:6888')
const enabled = ref(false)

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) {
      name.value = ''
      protocol.value = 'TCP'
      lanPort.value = 18888
      forwardTarget.value = '192.168.1.12:6888'
      enabled.value = false
    }
  }
)

function submitForm() {
  if (!name.value.trim() || !forwardTarget.value.trim() || lanPort.value < 1 || lanPort.value > 65535) return
  emit('submit', {
    name: name.value.trim(),
    protocol: protocol.value,
    lanPort: Number(lanPort.value),
    forwardTarget: forwardTarget.value.trim(),
    enabled: enabled.value,
    syncTargets: ['CF TXT', 'TG']
  })
}
</script>

<template>
  <div v-if="open" class="drawer-backdrop" @click.self="emit('close')">
    <div class="drawer" role="dialog" aria-modal="true" aria-label="新增打洞通道">
      <div class="drawer-hd">
        <h3>新增 STUN 打洞通道</h3>
        <button type="button" class="btn sm subtle" @click="emit('close')">关闭</button>
      </div>

      <label class="field">
        <span>通道名称</span>
        <input v-model="name" class="inp" placeholder="例如 WG 回家 / SS 回家" />
      </label>

      <div class="field">
        <span class="lbl">协议类型</span>
        <div class="tabs">
          <button type="button" :class="{ on: protocol === 'TCP' }" @click="protocol = 'TCP'">TCP</button>
          <button type="button" :class="{ on: protocol === 'UDP' }" @click="protocol = 'UDP'">UDP</button>
        </div>
      </div>

      <label class="field">
        <span>固定内网打洞端口（与路由器静态 DNAT 外网口一致）</span>
        <input v-model.number="lanPort" type="number" min="1" max="65535" class="inp mono tnum" />
      </label>

      <label class="field">
        <span>爱快静态 DNAT 直通目标（IP:端口）</span>
        <input v-model="forwardTarget" class="inp mono" placeholder="192.168.1.1:50000" />
      </label>

      <label class="chk-row">
        <input v-model="enabled" type="checkbox" />
        <span>创建后立即标记为启用（安全建议：先停用核对后再启）</span>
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
  max-width: 440px;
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
  font-size: 12px;
  font-weight: 600;
  color: var(--ink-muted);
}
.lbl {
  font-size: 12px;
  font-weight: 600;
  color: var(--ink-muted);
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
