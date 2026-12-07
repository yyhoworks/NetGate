<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import DomainChipInput from './DomainChipInput.vue'

export type DdnsModalMode = 'ipv6' | 'ipv4' | 'policy'

export interface DdnsModalData {
  netInterface: string
  ddnsTtl: number
  ddnsIntervalSec: number
  ddnsIpv6Enabled: boolean
  ddnsIpv6Domains: string[]
  ddnsIpv6GetType: 'netInterface' | 'url'
  ddnsIpv6Url: string
  ddnsIpv6Reg: string
  ddnsIpv4Enabled: boolean
  ddnsIpv4Domains: string[]
  ddnsIpv4GetType: 'netInterface' | 'url'
  ddnsIpv4Url: string
}

const props = defineProps<{
  open: boolean
  mode: DdnsModalMode
  initial: DdnsModalData | null
  localIpv6Display: string
  saving: boolean
  privacyMode?: boolean
}>()

const emit = defineEmits<{
  close: []
  submit: [payload: DdnsModalData]
}>()

const draft = ref<DdnsModalData>({
  netInterface: 'eth0',
  ddnsTtl: 120,
  ddnsIntervalSec: 120,
  ddnsIpv6Enabled: true,
  ddnsIpv6Domains: [],
  ddnsIpv6GetType: 'netInterface',
  ddnsIpv6Url: 'https://6.ipw.cn',
  ddnsIpv6Reg: '@1',
  ddnsIpv4Enabled: false,
  ddnsIpv4Domains: [],
  ddnsIpv4GetType: 'url',
  ddnsIpv4Url: 'https://4.ipw.cn'
})

const modeSnapshot = ref<DdnsModalMode>(props.mode)

watch(
  () => [props.open, props.mode] as const,
  ([isOpen], [wasOpen]) => {
    if (!isOpen || !props.initial) return
    if (wasOpen && isOpen && props.mode === modeSnapshot.value) return
    modeSnapshot.value = props.mode
    draft.value = {
      ...props.initial,
      ddnsIpv6Domains: [...props.initial.ddnsIpv6Domains],
      ddnsIpv4Domains: [...props.initial.ddnsIpv4Domains]
    }
  }
)

function onKeydown(e: KeyboardEvent) {
  if (props.open && e.key === 'Escape') emit('close')
}
onMounted(() => document.addEventListener('keydown', onKeydown))
onBeforeUnmount(() => document.removeEventListener('keydown', onKeydown))

function onSave() {
  emit('submit', {
    ...draft.value,
    netInterface: draft.value.netInterface.trim() || 'eth0',
    ddnsTtl: Math.min(86400, Math.max(60, Number(draft.value.ddnsTtl) || 120)),
    ddnsIntervalSec: Math.min(3600, Math.max(60, Number(draft.value.ddnsIntervalSec) || 120)),
    ddnsIpv6Domains: draft.value.ddnsIpv6Domains.map((s) => s.trim().toLowerCase()).filter(Boolean),
    ddnsIpv4Domains: draft.value.ddnsIpv4Domains.map((s) => s.trim().toLowerCase()).filter(Boolean)
  })
}
</script>

<template>
  <div v-if="open" class="modal-backdrop" @click.self="emit('close')">
    <div
      class="modal-dialog"
      :class="{ sm: mode === 'policy' }"
      role="dialog"
      aria-modal="true"
      :aria-label="mode === 'ipv6' ? '编辑 IPv6 同步任务' : mode === 'ipv4' ? '编辑 IPv4 同步任务' : '调整全局调度策略'"
    >
      <div class="modal-hd">
        <h3>
          <span v-if="mode === 'ipv6'">编辑 IPv6 (AAAA) 同步任务</span>
          <span v-else-if="mode === 'ipv4'">编辑 IPv4 (A) 同步任务</span>
          <span v-else>调整 ddns-go 全局调度策略</span>
          <span class="layer-pill editable">热写入 ddns-go.yaml</span>
        </h3>
        <button type="button" class="btn sm subtle" @click="emit('close')">关闭</button>
      </div>

      <div v-if="privacyMode && mode !== 'policy'" class="modal-body">
        <div class="tile">
          <strong>当前处于隐私脱敏截图模式</strong>
          <span class="faint">为避免在编辑弹窗中暴露明文域名与查询接口，请先关闭顶栏「隐私已隐藏」后再编辑任务。</span>
        </div>
      </div>

      <div v-else-if="mode === 'policy'" class="modal-body">
        <div class="tile">
          <span class="muted tip-txt">以下参数全局作用于所有已启用的 IPv6 / IPv4 同步任务，保存后将原子更新 <code class="mono">ddns-go.yaml</code>。</span>
        </div>
        <div class="two-col">
          <label class="field">
            <span class="field-lbl"><span>DNS TTL</span><span class="field-hint">60–86400</span></span>
            <div class="inp-unit-wrap">
              <input v-model.number="draft.ddnsTtl" type="number" min="60" max="86400" class="inp mono tnum" />
              <span class="inp-unit">秒</span>
            </div>
          </label>
          <label class="field">
            <span class="field-lbl"><span>同步检查周期</span><span class="field-hint">60–3600</span></span>
            <div class="inp-unit-wrap">
              <input v-model.number="draft.ddnsIntervalSec" type="number" min="60" max="3600" class="inp mono tnum" />
              <span class="inp-unit">秒</span>
            </div>
          </label>
        </div>
      </div>

      <div v-else-if="mode === 'ipv6'" class="modal-body">
        <div class="opt-list">
          <div class="opt-row">
            <div>
              <div class="opt-title">启用 IPv6 (AAAA) 自动同步</div>
              <div class="opt-sub">当前探测：{{ localIpv6Display }}</div>
            </div>
            <button
              type="button"
              class="sw"
              :class="{ on: draft.ddnsIpv6Enabled }"
              role="switch"
              :aria-checked="draft.ddnsIpv6Enabled"
              aria-label="启用 IPv6 自动同步"
              @click="draft.ddnsIpv6Enabled = !draft.ddnsIpv6Enabled"
            />
          </div>
        </div>

        <div class="field">
          <div class="field-lbl">
            <span>解析域名列表（回车添加，支持泛域名）</span>
            <span class="field-hint">{{ draft.ddnsIpv6Domains.length }} 个域名</span>
          </div>
          <DomainChipInput v-model="draft.ddnsIpv6Domains" aria-label="IPv6 解析域名列表" placeholder="*.example.com" />
        </div>

        <div class="field">
          <span class="field-lbl">公网 IPv6 获取方式</span>
          <div class="tabs mode-tabs">
            <button type="button" :class="{ on: draft.ddnsIpv6GetType === 'netInterface' }" @click="draft.ddnsIpv6GetType = 'netInterface'">通过本机网卡</button>
            <button type="button" :class="{ on: draft.ddnsIpv6GetType === 'url' }" @click="draft.ddnsIpv6GetType = 'url'">通过公网接口 URL</button>
          </div>
        </div>

        <div class="two-col">
          <label class="field">
            <span class="field-lbl">{{ draft.ddnsIpv6GetType === 'netInterface' ? '监听网卡名' : '查询 URL' }}</span>
            <input v-if="draft.ddnsIpv6GetType === 'netInterface'" v-model="draft.netInterface" class="inp mono" placeholder="eth0" />
            <input v-else v-model="draft.ddnsIpv6Url" class="inp mono" placeholder="https://6.ipw.cn" />
          </label>
          <label class="field">
            <span class="field-lbl"><span>IPv6 匹配规则 (ipv6reg)</span><span class="field-hint">如 @1</span></span>
            <input v-model="draft.ddnsIpv6Reg" class="inp mono" placeholder="@1" />
          </label>
        </div>
      </div>

      <div v-else class="modal-body">
        <div class="opt-list">
          <div class="opt-row">
            <div>
              <div class="opt-title">启用 IPv4 (A) 自动同步</div>
              <div class="opt-sub">CGNAT 宽带下建议关闭，交由「打洞直通」Natter 维护 A / TXT</div>
            </div>
            <button
              type="button"
              class="sw"
              :class="{ on: draft.ddnsIpv4Enabled }"
              role="switch"
              :aria-checked="draft.ddnsIpv4Enabled"
              aria-label="启用 IPv4 自动同步"
              @click="draft.ddnsIpv4Enabled = !draft.ddnsIpv4Enabled"
            />
          </div>
        </div>

        <div class="field">
          <div class="field-lbl">
            <span>解析域名列表（回车添加）</span>
            <span class="field-hint">{{ draft.ddnsIpv4Domains.length }} 个域名</span>
          </div>
          <DomainChipInput v-model="draft.ddnsIpv4Domains" aria-label="IPv4 解析域名列表" placeholder="输入需同步公网 IPv4 的域名" />
        </div>

        <div class="two-col">
          <div class="field">
            <span class="field-lbl">公网 IPv4 获取方式</span>
            <div class="tabs mode-tabs">
              <button type="button" :class="{ on: draft.ddnsIpv4GetType === 'url' }" @click="draft.ddnsIpv4GetType = 'url'">公网接口 URL</button>
              <button type="button" :class="{ on: draft.ddnsIpv4GetType === 'netInterface' }" @click="draft.ddnsIpv4GetType = 'netInterface'">本机网卡</button>
            </div>
          </div>
          <label class="field">
            <span class="field-lbl">{{ draft.ddnsIpv4GetType === 'netInterface' ? '监听网卡名' : '查询 URL' }}</span>
            <input v-if="draft.ddnsIpv4GetType === 'netInterface'" v-model="draft.netInterface" class="inp mono" placeholder="eth0" />
            <input v-else v-model="draft.ddnsIpv4Url" class="inp mono" placeholder="https://4.ipw.cn" />
          </label>
        </div>
      </div>

      <div class="modal-foot">
        <span class="faint foot-tip">按 Esc 快速关闭</span>
        <div class="modal-acts">
          <button type="button" class="btn subtle" @click="emit('close')">取消</button>
          <button v-if="!privacyMode || mode === 'policy'" type="button" class="btn pri" :disabled="saving" @click="onSave">
            {{ saving ? '保存中...' : '保存并生成 ddns-go.yaml' }}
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
.mode-tabs {
  align-self: flex-start;
}
.tip-txt,
.foot-tip {
  font-size: 12px;
}
@media (max-width: 640px) {
  .two-col {
    grid-template-columns: 1fr;
  }
}
</style>
