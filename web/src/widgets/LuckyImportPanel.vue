<script setup lang="ts">
import { ref, watch } from 'vue'

export interface LuckyProxyPreview {
  name: string
  host: string
  target: string
  mode: string
  originalEnabled: boolean
  willEnable: boolean
  exists: boolean
}

export interface LuckyTunnelPreview {
  id: string
  name: string
  protocol: string
  lanPort: number
  forwardTarget: string
  originalEnabled: boolean
  willEnable: boolean
  exists: boolean
}

export interface LuckyFormPayload {
  baseUrl: string
  openToken: string
  forceDisabled: boolean
  clearDemoFirst: boolean
}

defineProps<{
  loading: boolean
  applying: boolean
  proxies: readonly LuckyProxyPreview[]
  tunnels: readonly LuckyTunnelPreview[]
  warnings: readonly string[]
  hasPreview: boolean
  privacyMode?: boolean
}>()

const emit = defineEmits<{
  preview: [payload: LuckyFormPayload]
  apply: [payload: LuckyFormPayload]
  invalidate: []
}>()

const baseUrl = ref('http://192.168.1.5:16601/lucky')
const openToken = ref('')
const forceDisabled = ref(true)
const clearDemoFirst = ref(true)

watch([baseUrl, openToken, forceDisabled, clearDemoFirst], () => {
  emit('invalidate')
})

function currentPayload(): LuckyFormPayload {
  return {
    baseUrl: baseUrl.value.trim(),
    openToken: openToken.value.trim(),
    forceDisabled: forceDisabled.value,
    clearDemoFirst: clearDemoFirst.value
  }
}
</script>

<template>
  <div class="card">
    <div class="card-hd">
      <h2>从 Lucky 一键只读迁移（安全模式零影响现网）</h2>
      <div class="sp" />
      <span class="tag ok pill">OpenToken 仅当次读取 · 绝不落盘</span>
    </div>

    <div class="form-narrow">
      <label class="field">
        <span>Lucky 管理地址（含端口与安全入口路径）</span>
        <input
          v-if="privacyMode"
          value="http://192.168.•••.•••:••••/•••"
          readonly
          class="inp mono"
          title="关闭顶栏「隐藏隐私」后可编辑管理地址"
        />
        <input v-else v-model="baseUrl" class="inp mono" placeholder="http://192.168.1.5:16601/lucky" />
      </label>
      <label class="field">
        <span>Lucky OpenToken（在 Lucky 后台「设置 → 开发者」临时开启获取）</span>
        <input v-model="openToken" type="password" class="inp mono" placeholder="粘贴 Lucky OpenToken" />
      </label>

      <label class="chk-row">
        <input v-model="forceDisabled" type="checkbox" />
        <span><strong>全部导入为停用态</strong>（推荐：仅迁入配置核对，不触发现网流量或 DNS 变动）</span>
      </label>
      <label class="chk-row">
        <input v-model="clearDemoFirst" type="checkbox" />
        <span>导入前清空当前演示数据（导入前系统会自动先打一份回滚快照）</span>
      </label>

      <div class="btn-row">
        <button
          type="button"
          class="btn subtle"
          :disabled="loading || !baseUrl.trim() || !openToken.trim()"
          @click="emit('preview', currentPayload())"
        >
          {{ loading ? '读取中...' : '1. 读取并预览' }}
        </button>
        <button
          type="button"
          class="btn pri"
          :disabled="applying || !hasPreview"
          @click="emit('apply', currentPayload())"
        >
          {{ applying ? '导入中...' : '2. 确认安全导入' }}
        </button>
      </div>
    </div>

    <div v-if="warnings.length > 0" class="warn-box">
      <div v-for="w in warnings" :key="w">{{ w }}</div>
    </div>

    <div v-if="hasPreview" class="preview-block">
      <div class="sec-title">待导入反向代理（{{ proxies.length }} 条）</div>
      <div class="tbl-wrap">
        <table class="tbl">
          <thead>
            <tr>
              <th>服务 / 域名</th>
              <th>内网目标</th>
              <th>分类</th>
              <th>导入后状态</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="p in proxies" :key="p.host" :class="{ 'row-disabled': !p.willEnable }">
              <td>
                <div class="rule-title strong-txt">{{ p.name }}</div>
                <div class="mono faint">{{ p.host }}</div>
              </td>
              <td class="mono">{{ p.target }}</td>
              <td><span class="tag">{{ p.mode === 'admin' ? '管理入口(30m)' : '常驻' }}</span></td>
              <td>
                <span v-if="p.exists" class="tag warn pill">已存在将跳过</span>
                <span v-else class="tag pill" :class="p.willEnable ? 'ok' : ''">{{ p.willEnable ? '启用' : '已停用' }}</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="sec-title">待导入 STUN 打洞（{{ tunnels.length }} 条）</div>
      <div class="tbl-wrap">
        <table class="tbl">
          <thead>
            <tr>
              <th>名称</th>
              <th>协议 / 固定口</th>
              <th>目标地址</th>
              <th>导入后状态</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="t in tunnels" :key="t.id" :class="{ 'row-disabled': !t.willEnable }">
              <td><strong class="rule-title">{{ t.name }}</strong></td>
              <td class="mono tnum">{{ t.protocol }} :{{ t.lanPort }}</td>
              <td class="mono tnum">{{ t.forwardTarget }}</td>
              <td>
                <span v-if="t.exists" class="tag warn pill">已存在将跳过</span>
                <span v-else class="tag pill" :class="t.willEnable ? 'ok' : ''">{{ t.willEnable ? '启用' : '已停用' }}</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<style scoped>
.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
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
.btn-row {
  display: flex;
  gap: 10px;
  padding-top: 4px;
}
.warn-box {
  background: var(--warn-soft);
  color: var(--warn);
  border-radius: var(--r-tile);
  padding: 10px 14px;
  font-size: 12.5px;
}
.preview-block {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding-top: 8px;
  border-top: 1px solid var(--line);
}
.sec-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--ink-muted);
}
.strong-txt {
  font-weight: 600;
}
</style>
