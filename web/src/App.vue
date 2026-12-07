<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeftRight, Eye, EyeOff, Globe, LayoutGrid, List, Lock, PanelLeft, Settings } from '@lucide/vue'
import { maskFreeText } from './adapters/privacy'
import { usePrivacyMode } from './composables/usePrivacyMode'
import { useToast } from './composables/useToast'
import logoUrl from './assets/logo.png'

const route = useRoute()
const router = useRouter()
const { toastMessage, toastVisible, showToast } = useToast()
const { privacyMode, togglePrivacyMode } = usePrivacyMode()

const dark = ref(false)
const miniSide = ref(false)
const wideMode = ref(false)

const navGroups = [
  {
    label: '概览',
    items: [{ path: '/', label: '仪表盘', icon: LayoutGrid }]
  },
  {
    label: '核心服务',
    items: [
      { path: '/proxy', label: '反向代理', icon: Globe },
      { path: '/tunnel', label: '打洞直通', icon: ArrowLeftRight },
      { path: '/ddns', label: '动态域名', icon: List },
      { path: '/certs', label: '证书管理', icon: Lock }
    ]
  },
  {
    label: '维护',
    items: [{ path: '/settings', label: '系统设置', icon: Settings }]
  }
] as const

const pageTitle = computed(() => String(route.meta.title || '仪表盘'))

function toggleTheme() {
  dark.value = !dark.value
  document.documentElement.dataset.theme = dark.value ? 'dark' : 'light'
}

function toggleSide() {
  miniSide.value = !miniSide.value
  document.documentElement.dataset.side = miniSide.value ? 'mini' : 'full'
}

function setWidth(wide: boolean) {
  wideMode.value = wide
  document.documentElement.dataset.width = wide ? 'wide' : 'std'
}

function onTogglePrivacy() {
  togglePrivacyMode()
  showToast(privacyMode.value ? '已开启隐私脱敏模式，全站敏感信息已打码，可安心截图' : '已恢复明文显示')
}
</script>

<template>
  <div class="shell">
    <aside class="side">
      <div class="brand-row">
        <img :src="logoUrl" alt="NetGate" class="brand-mark" width="30" height="30" />
        <div v-if="!miniSide" class="brand-text">
          <div class="brand-name">NetGate</div>
          <div class="brand-sub">外网入口控制台</div>
        </div>
        <button type="button" class="side-toggle" aria-label="折叠侧栏" @click="toggleSide">
          <PanelLeft :size="15" />
        </button>
      </div>

      <div class="nav-scroll">
        <div v-for="grp in navGroups" :key="grp.label">
          <div v-if="!miniSide" class="nav-group-label">{{ grp.label }}</div>
          <nav class="nav-list">
            <button
              v-for="item in grp.items"
              :key="item.path"
              type="button"
              class="nav-item"
              :class="{ active: route.path === item.path, mini: miniSide }"
              @click="router.push(item.path)"
            >
              <component :is="item.icon" :size="16" />
              <span v-if="!miniSide" class="nav-lbl">{{ item.label }}</span>
            </button>
          </nav>
        </div>
      </div>

      <div class="side-foot">
        <div class="mem-row">
          <span v-if="!miniSide">Alpine 节点</span>
          <span class="mono tnum">84 / 217M</span>
        </div>
        <div class="bar-track">
          <div class="bar-fill" style="transform: scaleX(0.39)" />
        </div>
        <div v-if="!miniSide" class="host-meta mono">GOMEMLIMIT 已启用</div>
      </div>
    </aside>

    <div class="main">
      <header class="topbar">
        <div class="topbar-inner">
          <h1 class="page-title">{{ pageTitle }}</h1>
          <div class="sp" />
          <button
            type="button"
            class="btn sm privacy-btn"
            :class="{ on: privacyMode }"
            :aria-pressed="privacyMode"
            title="一键隐藏全站域名、IP、邮箱与凭据，方便截图分享"
            @click="onTogglePrivacy"
          >
            <EyeOff v-if="privacyMode" :size="14" />
            <Eye v-else :size="14" />
            <span>{{ privacyMode ? '隐私已隐藏' : '隐藏隐私' }}</span>
          </button>
          <div class="seg sm" title="切换内容区最大宽度">
            <button type="button" :class="{ on: !wideMode }" @click="setWidth(false)">1280px</button>
            <button type="button" :class="{ on: wideMode }" @click="setWidth(true)">1480px</button>
          </div>
          <button type="button" class="btn sm" @click="toggleTheme">{{ dark ? '浅色' : '暗夜' }}</button>
        </div>
      </header>
      <main class="content">
        <div v-if="privacyMode" class="privacy-banner">
          <div class="privacy-msg">
            <span class="privacy-dot" />
            <strong>隐私脱敏截图模式已开启</strong>
            <span class="privacy-sub">全站域名、IPv6/IPv4、打洞端口、内网后端、邮箱、Webhook 与日志均已自动去敏。</span>
          </div>
          <button type="button" class="btn sm privacy-restore" @click="onTogglePrivacy">恢复明文</button>
        </div>
        <RouterView />
      </main>
    </div>

    <div class="toast" :class="{ show: toastVisible }">{{ maskFreeText(toastMessage, privacyMode) }}</div>
  </div>
</template>

<style scoped>
.shell {
  display: grid;
  grid-template-columns: var(--side-w) minmax(0, 1fr);
  min-height: 100vh;
  transition: grid-template-columns 0.18s ease;
}
.side {
  position: sticky;
  top: 0;
  height: 100vh;
  background: var(--card);
  border-right: 1px solid var(--line);
  padding: 14px 10px 12px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.brand-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 2px 6px;
}
.brand-mark {
  width: 30px;
  height: 30px;
  border-radius: 8px;
  object-fit: cover;
  display: block;
  flex: none;
}
.brand-text {
  flex: 1;
  min-width: 0;
}
.brand-name {
  font-size: 15px;
  font-weight: 700;
  line-height: 1.15;
}
.brand-sub {
  font-size: 11px;
  color: var(--ink-faint);
}
.side-toggle {
  width: 28px;
  height: 28px;
  border: 0;
  border-radius: var(--r-pill);
  background: transparent;
  color: var(--ink-faint);
  display: grid;
  place-items: center;
}
.side-toggle:hover {
  background: var(--fill);
  color: var(--ink);
}
.nav-scroll {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.nav-group-label {
  font-size: 11px;
  font-weight: 600;
  color: var(--ink-faint);
  padding: 0 10px 4px;
}
.nav-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.nav-item {
  height: 36px;
  border: 0;
  border-radius: 10px;
  background: transparent;
  color: var(--ink-muted);
  padding: 0 10px;
  display: flex;
  align-items: center;
  gap: 10px;
  font-weight: 500;
}
.nav-item.mini {
  justify-content: center;
  padding: 0;
}
.nav-item:hover {
  background: var(--fill);
  color: var(--ink);
}
.nav-item.active {
  background: var(--nav-active-bg);
  color: var(--nav-active-ink);
  font-weight: 600;
}
.side-foot {
  padding: 10px 8px 4px;
  border-top: 1px solid var(--line);
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.mem-row {
  display: flex;
  justify-content: space-between;
  font-size: 11.5px;
  color: var(--ink-muted);
}
.host-meta {
  font-size: 11px;
  color: var(--ink-faint);
}
.main {
  min-width: 0;
  display: flex;
  flex-direction: column;
}
.topbar {
  position: sticky;
  top: 0;
  z-index: 15;
  height: var(--topbar-h);
  background: var(--card);
  border-bottom: 1px solid var(--line);
  padding: 0 24px;
  display: flex;
  align-items: center;
}
.topbar-inner {
  width: 100%;
  max-width: var(--cmax);
  margin: 0 auto;
  display: flex;
  align-items: center;
  gap: 10px;
}
.page-title {
  margin: 0;
  font-size: 17px;
  font-weight: 600;
}
.sp {
  flex: 1;
}
.content {
  width: 100%;
  max-width: var(--cmax);
  margin: 0 auto;
  padding: 20px 24px 40px;
}
.toast {
  position: fixed;
  bottom: 22px;
  right: 24px;
  z-index: 60;
  background: var(--ink);
  color: var(--card);
  padding: 10px 16px;
  border-radius: var(--r-pill);
  font-size: 12.5px;
  font-weight: 500;
  box-shadow: var(--shadow-pop);
  opacity: 0;
  transform: translateY(8px);
  pointer-events: none;
  transition: opacity 0.18s, transform 0.18s;
}
.toast.show {
  opacity: 1;
  transform: translateY(0);
}
</style>
