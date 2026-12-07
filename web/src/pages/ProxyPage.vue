<script setup lang="ts">
import { computed, ref } from 'vue'
import { SERVICE_PRESETS, resolveServicePreset } from '../adapters/servicePresets'

const selectedId = ref('emby')
const preset = computed(() => resolveServicePreset(selectedId.value))
</script>

<template>
  <div class="card">
    <div class="card-hd">
      <h2>反向代理规则与服务预设</h2>
      <span class="tag pill">Caddy 双端口 :443 / :6888</span>
    </div>
    <div class="preset-bar">
      <button
        v-for="item in SERVICE_PRESETS"
        :key="item.id"
        type="button"
        class="btn sm"
        :class="item.id === selectedId ? 'pri' : 'subtle'"
        @click="selectedId = item.id"
      >
        {{ item.label }}
      </button>
    </div>
    <div class="tile">
      <div><strong>{{ preset.label }}</strong> · <span class="mono">{{ preset.defaultTarget }}</span></div>
      <div class="faint">{{ preset.summary }}</div>
    </div>
  </div>
</template>

<style scoped>
.card-hd {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.card-hd h2 {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
}
.preset-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
</style>
