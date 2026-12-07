<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeftRight, Globe, LayoutGrid, List, Lock, PanelLeft, Settings } from '@lucide/vue'

const route = useRoute()
const router = useRouter()

const dark = ref(false)
const miniSide = ref(false)

const navItems = [
  { path: '/', label: '仪表盘', icon: LayoutGrid },
  { path: '/proxy', label: '反向代理', icon: Globe },
  { path: '/tunnel', label: '打洞直通', icon: ArrowLeftRight },
  { path: '/ddns', label: '动态域名', icon: List },
  { path: '/certs', label: '证书管理', icon: Lock },
  { path: '/settings', label: '系统设置', icon: Settings }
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
</script>

<template>
  <div class="shell">
    <aside class="side">
      <div class="brand-row">
        <div class="brand-mark">N</div>
        <span v-if="!miniSide" class="brand-name">NetGate</span>
        <button type="button" class="side-toggle" aria-label="折叠侧栏" @click="toggleSide">
          <PanelLeft :size="15" />
        </button>
      </div>
      <nav class="nav-list">
        <button
          v-for="item in navItems"
          :key="item.path"
          type="button"
          class="nav-item"
          :class="{ active: route.path === item.path }"
          @click="router.push(item.path)"
        >
          <component :is="item.icon" :size="16" />
          <span v-if="!miniSide" class="nav-lbl">{{ item.label }}</span>
        </button>
      </nav>
    </aside>

    <div class="main">
      <header class="topbar">
        <div class="topbar-inner">
          <h1 class="page-title">{{ pageTitle }}</h1>
          <div class="sp" />
          <button type="button" class="btn sm" @click="toggleTheme">{{ dark ? '浅色' : '暗夜' }}</button>
        </div>
      </header>
      <main class="content">
        <RouterView />
      </main>
    </div>
  </div>
</template>

<style scoped>
.shell {
  display: grid;
  grid-template-columns: var(--side-w) minmax(0, 1fr);
  min-height: 100vh;
}
.side {
  position: sticky;
  top: 0;
  height: 100vh;
  background: var(--card);
  border-right: 1px solid var(--line);
  padding: 14px 10px;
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
  width: 28px;
  height: 28px;
  border-radius: 8px;
  background: var(--nav-active-bg);
  color: var(--nav-active-ink);
  font-weight: 700;
  display: grid;
  place-items: center;
}
.brand-name {
  font-size: 15px;
  font-weight: 700;
  flex: 1;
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
.nav-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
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
.nav-item:hover {
  background: var(--fill);
  color: var(--ink);
}
.nav-item.active {
  background: var(--nav-active-bg);
  color: var(--nav-active-ink);
  font-weight: 600;
}
.main {
  min-width: 0;
  display: flex;
  flex-direction: column;
}
.topbar {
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
  gap: 12px;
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
</style>
