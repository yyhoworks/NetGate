<script setup lang="ts">
export interface QuickAdminItem {
  id: string
  name: string
  host: string
  tempRemainingSec: number
  countdownText: string
}

export interface QuickAlwaysItem {
  id: string
  name: string
  host: string
  enabled: boolean
  publicUrl: string
}

defineProps<{
  totalCount: number
  activeCount: number
  adminItems: readonly QuickAdminItem[]
  alwaysItems: readonly QuickAlwaysItem[]
}>()

const emit = defineEmits<{
  addProxy: []
  viewAll: []
  toggleTemp: [id: string, currentlyOpen: boolean]
  toggleEnabled: [id: string, nextEnabled: boolean]
  copyUrl: [url: string]
}>()
</script>

<template>
  <div class="card span-8">
    <div class="card-hd">
      <h2>常用入口快捷控制</h2>
      <div class="sp" />
      <button type="button" class="btn sm ghost" @click="emit('addProxy')">+ 新增反代</button>
      <button type="button" class="btn sm subtle" @click="emit('viewAll')">管理 {{ totalCount }} 条</button>
    </div>

    <div class="sub-hd">
      <span>管理入口 · 临时放行 30 分钟</span>
      <span class="faint sub-tip">点击下方按钮即开，到点自动关停</span>
    </div>
    <div class="temp-grid">
      <div
        v-for="item in adminItems"
        :key="item.id"
        class="tile temp-tile"
        :class="{ open: item.tempRemainingSec > 0 }"
      >
        <div class="t-title trunc">{{ item.name }}</div>
        <div class="t-host mono trunc">{{ item.host }}</div>
        <button
          type="button"
          class="btn sm full-btn tnum"
          :class="item.tempRemainingSec > 0 ? 'danger' : 'admin-cta'"
          @click="emit('toggleTemp', item.id, item.tempRemainingSec > 0)"
        >
          {{ item.tempRemainingSec > 0 ? `剩余 ${item.countdownText} · 关闭` : '临时开 30m' }}
        </button>
      </div>
    </div>

    <div class="divider" />

    <div class="sub-hd">
      <span>常驻反代服务</span>
      <span class="faint sub-tip">点击域名复制 · 右侧即时开关</span>
    </div>
    <div class="proxy-mini-grid">
      <div
        v-for="item in alwaysItems"
        :key="item.id"
        class="tile proxy-mini"
        :class="{ 'is-off': !item.enabled }"
      >
        <button type="button" class="pm-info" @click="emit('copyUrl', item.publicUrl)">
          <div class="pm-name trunc">{{ item.name }}</div>
          <div class="pm-host mono trunc">{{ item.host }}</div>
        </button>
        <button
          type="button"
          class="sw"
          :class="{ on: item.enabled }"
          role="switch"
          :aria-checked="item.enabled"
          :aria-label="`切换 ${item.name}`"
          @click="emit('toggleEnabled', item.id, !item.enabled)"
        />
      </div>
    </div>

    <div class="card-foot">
      <span>已启用 {{ activeCount }} / {{ totalCount }} 条反代规则 · 双端口 :443 / :6888</span>
      <button type="button" class="btn sm subtle" @click="emit('viewAll')">全部规则</button>
    </div>
  </div>
</template>

<style scoped>
.sub-hd {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  font-weight: 600;
  color: var(--ink-muted);
}
.sub-tip {
  font-weight: 400;
}
.divider {
  border-top: 1px solid var(--line);
  margin: 2px 0;
}
.temp-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}
.temp-tile {
  padding: 12px;
  gap: 6px;
}
.temp-tile.open {
  background: var(--warn-soft);
}
.t-title {
  font-size: 13px;
  font-weight: 600;
}
.t-host {
  font-size: 11.5px;
  color: var(--ink-faint);
}
.full-btn {
  width: 100%;
  margin-top: auto;
}
.admin-cta {
  background: var(--card);
  border-color: var(--line-strong);
  color: var(--ink);
  font-weight: 600;
}
.admin-cta:hover {
  background: var(--fill2);
}
.proxy-mini-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
}
.proxy-mini {
  flex-direction: row;
  align-items: center;
  justify-content: space-between;
  padding: 10px 12px;
  gap: 10px;
}
.pm-info {
  border: 0;
  background: transparent;
  padding: 0;
  text-align: left;
  min-width: 0;
  flex: 1;
}
.pm-name {
  font-size: 13px;
  font-weight: 600;
}
.pm-host {
  font-size: 11.5px;
  color: var(--ink-faint);
}
.proxy-mini.is-off .pm-name {
  text-decoration: line-through;
  color: var(--ink-faint);
}
@media (max-width: 960px) {
  .temp-grid,
  .proxy-mini-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (max-width: 640px) {
  .temp-grid,
  .proxy-mini-grid {
    grid-template-columns: 1fr;
  }
}
</style>
