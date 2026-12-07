<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import {
  createProxy,
  deleteProxy,
  listProxies,
  previewCaddyfile,
  tempOpenProxy,
  updateProxy,
  type CaddyPreview,
  type ProxyRule
} from '../api/client'
import { SERVICE_PRESETS } from '../adapters/servicePresets'
import { filterProxies, formatCountdown, type ProxyFilter } from '../adapters/formatters'
import { useToast } from '../composables/useToast'
import ProxyDrawer, { type DrawerProxySubmit } from '../widgets/ProxyDrawer.vue'

const { showToast } = useToast()

const proxies = ref<ProxyRule[]>([])
const filter = ref<ProxyFilter>('all')
const query = ref('')
const drawerOpen = ref(false)
const editingRule = ref<ProxyRule | null>(null)
const caddyPreview = ref<CaddyPreview | null>(null)

const counts = computed(() => ({
  all: proxies.value.length,
  on: proxies.value.filter((p) => p.enabled).length,
  temp: proxies.value.filter((p) => p.tempRemainingSec > 0).length,
  off: proxies.value.filter((p) => !p.enabled && p.tempRemainingSec === 0).length
}))

const visibleList = computed(() => filterProxies(proxies.value, filter.value, query.value))

async function load() {
  try {
    proxies.value = await listProxies()
  } catch (err) {
    showToast(err instanceof Error ? err.message : '加载反代列表失败')
  }
}

function openCreate() {
  editingRule.value = null
  drawerOpen.value = true
}

function openEdit(rule: ProxyRule) {
  editingRule.value = rule
  drawerOpen.value = true
}

async function onSubmitDrawer(payload: DrawerProxySubmit) {
  try {
    if (payload.id) {
      await updateProxy(payload.id, {
        name: payload.name,
        host: payload.host,
        extraHosts: payload.extraHosts,
        target: payload.target,
        mode: payload.mode,
        preset: payload.preset,
        websocket: payload.websocket,
        tlsInsecureSkipVerify: payload.tlsInsecureSkipVerify,
        lanOnly: payload.lanOnly
      })
      showToast(`已更新 ${payload.name} 并重新校验 Caddyfile`)
    } else {
      await createProxy({
        name: payload.name,
        host: payload.host,
        extraHosts: payload.extraHosts,
        target: payload.target,
        mode: payload.mode,
        preset: payload.preset,
        websocket: payload.websocket,
        tlsInsecureSkipVerify: payload.tlsInsecureSkipVerify,
        lanOnly: payload.lanOnly
      })
      showToast(`已新增 ${payload.name} 并生成 Caddyfile`)
    }
    drawerOpen.value = false
    editingRule.value = null
    await load()
  } catch (err) {
    showToast(err instanceof Error ? err.message : '保存失败')
  }
}

async function onToggle(rule: ProxyRule) {
  try {
    await updateProxy(rule.id, { enabled: !rule.enabled })
    await load()
    showToast(`${rule.name} 已${rule.enabled ? '停用' : '启用'}并同步 Caddyfile`)
  } catch (err) {
    showToast(err instanceof Error ? err.message : '切换失败')
  }
}

async function onTemp(rule: ProxyRule) {
  try {
    const closeNow = rule.tempRemainingSec > 0
    await tempOpenProxy(rule.id, closeNow ? 0 : 30)
    await load()
    showToast(closeNow ? `${rule.name} 已立即关停` : `${rule.name} 已临时放行 30 分钟`)
  } catch (err) {
    showToast(err instanceof Error ? err.message : '操作失败')
  }
}

async function onDelete(rule: ProxyRule) {
  if (!window.confirm(`确定删除反向代理「${rule.name}」吗？`)) return
  try {
    await deleteProxy(rule.id)
    await load()
    showToast(`已删除 ${rule.name}`)
  } catch (err) {
    showToast(err instanceof Error ? err.message : '删除失败')
  }
}

async function openCaddyPreview() {
  try {
    caddyPreview.value = await previewCaddyfile()
  } catch (err) {
    showToast(err instanceof Error ? err.message : '读取预览失败')
  }
}

let timer: ReturnType<typeof setInterval> | null = null
onMounted(() => {
  load()
  timer = setInterval(() => {
    for (const p of proxies.value) {
      if (p.tempRemainingSec > 0) p.tempRemainingSec -= 1
    }
  }, 1000)
})
onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
})
</script>

<template>
  <div class="card">
    <div class="toolbar">
      <div class="tabs">
        <button type="button" :class="{ on: filter === 'all' }" @click="filter = 'all'">全部 ({{ counts.all }})</button>
        <button type="button" :class="{ on: filter === 'on' }" @click="filter = 'on'">运行中 ({{ counts.on }})</button>
        <button type="button" :class="{ on: filter === 'temp' }" @click="filter = 'temp'">临时放行 ({{ counts.temp }})</button>
        <button type="button" :class="{ on: filter === 'off' }" @click="filter = 'off'">已停用 ({{ counts.off }})</button>
      </div>
      <div class="sp" />
      <input v-model="query" class="inp sm search-box" placeholder="筛选服务名或域名..." />
      <button type="button" class="btn sm subtle" @click="openCaddyPreview">查看 Caddyfile</button>
      <button type="button" class="btn sm pri" @click="openCreate">+ 新增反代</button>
    </div>

    <div class="tbl-wrap">
      <table class="tbl">
        <thead>
          <tr>
            <th>服务 / 域名</th>
            <th>后端目标</th>
            <th>状态 / 属性</th>
            <th>操作</th>
            <th class="num">开关</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="p in visibleList"
            :key="p.id"
            :class="{ 'row-disabled': !p.enabled && p.tempRemainingSec === 0 }"
          >
            <td>
              <div class="rule-title strong-txt">{{ p.name }}</div>
              <div class="mono faint sub-host">
                {{ p.host }}
                <span v-if="p.extraHosts && p.extraHosts.length > 0">
                  +{{ p.extraHosts.length }} ({{ p.extraHosts.join(', ') }})
                </span>
              </div>
            </td>
            <td class="mono">{{ p.target }}</td>
            <td>
              <span v-if="p.tempRemainingSec > 0" class="tag warn pill tnum">
                临时 {{ formatCountdown(p.tempRemainingSec) }}
              </span>
              <span v-else-if="p.enabled" class="tag ok pill">运行中</span>
              <span v-else class="tag pill">已停用</span>
              <span v-if="p.lanOnly" class="tag warn preset-gap">仅内网</span>
              <span class="tag preset-gap">{{ p.preset }}</span>
            </td>
            <td>
              <div class="act-row">
                <button type="button" class="btn sm ghost" @click="openEdit(p)">编辑</button>
                <button
                  v-if="p.mode === 'admin'"
                  type="button"
                  class="btn sm"
                  :class="p.tempRemainingSec > 0 ? 'danger' : 'subtle'"
                  @click="onTemp(p)"
                >
                  {{ p.tempRemainingSec > 0 ? '立即关闭' : '临时开 30m' }}
                </button>
                <button type="button" class="btn sm subtle" @click="onDelete(p)">删除</button>
              </div>
            </td>
            <td class="num">
              <button
                type="button"
                class="sw"
                :class="{ on: p.enabled }"
                role="switch"
                :aria-checked="p.enabled"
                :aria-label="`切换 ${p.name}`"
                @click="onToggle(p)"
              />
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="card-foot">
      <span>支持多域名绑定、LAN Only 403 访问限制与带路径后端重写</span>
      <span class="mono">data/gen/Caddyfile 原子渲染</span>
    </div>

    <ProxyDrawer
      :open="drawerOpen"
      :presets="SERVICE_PRESETS"
      :editing="editingRule"
      @close="drawerOpen = false"
      @submit="onSubmitDrawer"
    />

    <div v-if="caddyPreview" class="preview-backdrop" @click.self="caddyPreview = null">
      <div class="preview-modal" role="dialog" aria-modal="true">
        <div class="card-hd">
          <h2>已生成 Caddyfile 预览（{{ caddyPreview.activeCount }} 条生效）</h2>
          <div class="sp" />
          <button type="button" class="btn sm subtle" @click="caddyPreview = null">关闭</button>
        </div>
        <pre class="preview-code mono">{{ caddyPreview.content }}</pre>
      </div>
    </div>
  </div>
</template>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.toolbar .sp {
  flex: 1;
}
.search-box {
  width: 220px;
}
.strong-txt {
  font-weight: 600;
}
.sub-host {
  font-size: 11.5px;
  word-break: break-all;
}
.preset-gap {
  margin-left: 6px;
}
.act-row {
  display: flex;
  align-items: center;
  gap: 6px;
}
.preview-backdrop {
  position: fixed;
  inset: 0;
  background: var(--backdrop);
  z-index: 45;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}
.preview-modal {
  width: 100%;
  max-width: 720px;
  max-height: 82vh;
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: var(--r-modal);
  box-shadow: var(--shadow-pop);
  padding: 18px 20px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.preview-code {
  margin: 0;
  background: var(--fill);
  border-radius: var(--r-tile);
  padding: 14px;
  overflow: auto;
  font-size: 12px;
  line-height: 1.5;
}
</style>
