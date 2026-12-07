<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { ChevronDown } from '@lucide/vue'

export interface SplitActionOption {
  id: string
  label: string
  description: string
}

defineProps<{
  primaryLabel: string
  options: readonly SplitActionOption[]
}>()

const emit = defineEmits<{
  primary: []
  select: [id: string]
}>()

const open = ref(false)
const rootEl = ref<HTMLElement | null>(null)

function onDocClick(event: MouseEvent) {
  if (!rootEl.value?.contains(event.target as Node)) open.value = false
}

function choose(id: string) {
  open.value = false
  emit('select', id)
}

onMounted(() => document.addEventListener('click', onDocClick))
onBeforeUnmount(() => document.removeEventListener('click', onDocClick))
</script>

<template>
  <div ref="rootEl" class="split-wrap">
    <div class="split-btn">
      <button type="button" class="split-main" @click="emit('primary')">
        {{ primaryLabel }}
      </button>
      <button
        type="button"
        class="split-caret"
        aria-label="更多操作"
        :aria-expanded="open"
        @click.stop="open = !open"
      >
        <ChevronDown :size="13" />
      </button>
    </div>

    <div v-if="open" class="split-menu" role="menu">
      <button
        v-for="opt in options"
        :key="opt.id"
        type="button"
        role="menuitem"
        @click="choose(opt.id)"
      >
        <span class="sm-title">{{ opt.label }}</span>
        <span class="sm-desc">{{ opt.description }}</span>
      </button>
    </div>
  </div>
</template>

<style scoped>
.split-wrap {
  position: relative;
  display: inline-flex;
}
.split-btn {
  display: inline-flex;
  align-items: stretch;
  border-radius: var(--r-pill);
  overflow: hidden;
  background: var(--tint-bg);
}
.split-btn button {
  height: var(--ctl-h-sm);
  border: 0;
  background: transparent;
  color: var(--tint-ink);
  font-size: 12px;
  font-weight: 500;
  display: inline-flex;
  align-items: center;
}
.split-main {
  padding: 0 10px 0 12px;
}
.split-caret {
  padding: 0 9px 0 7px;
  border-left: 1px solid var(--line);
}
.split-btn button:hover {
  background: var(--tint-bg-hover);
}
.split-menu {
  position: absolute;
  top: calc(100% + 6px);
  right: 0;
  min-width: 196px;
  background: var(--card);
  border: 1px solid var(--line-strong);
  border-radius: 14px;
  box-shadow: var(--shadow-pop);
  padding: 5px;
  z-index: 35;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.split-menu button {
  border: 0;
  background: transparent;
  border-radius: 9px;
  padding: 8px 10px;
  text-align: left;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.split-menu button:hover {
  background: var(--fill);
}
.sm-title {
  font-size: 12.5px;
  font-weight: 500;
  color: var(--ink);
}
.sm-desc {
  font-size: 11px;
  color: var(--ink-faint);
}
</style>
