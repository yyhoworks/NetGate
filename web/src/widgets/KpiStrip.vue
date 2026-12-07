<script setup lang="ts">
export interface KpiCardItem {
  label: string
  tag: string
  tagTone?: 'ok' | 'warn' | 'info'
  value: string
  sub: string
}

defineProps<{
  items: readonly KpiCardItem[]
}>()
</script>

<template>
  <div class="bento-row">
    <div class="span-8 kpi-subgrid">
      <div v-for="item in items.slice(0, 3)" :key="item.label" class="card kpi-card">
        <div class="kpi-top">
          <span>{{ item.label }}</span>
          <span class="tag pill" :class="item.tagTone || 'ok'">{{ item.tag }}</span>
        </div>
        <div class="kpi-val tnum">{{ item.value }}</div>
        <div class="kpi-sub mono tnum trunc">{{ item.sub }}</div>
      </div>
    </div>
    <div v-if="items[3]" class="card kpi-card span-4">
      <div class="kpi-top">
        <span>{{ items[3].label }}</span>
        <span class="tag pill" :class="items[3].tagTone || 'ok'">{{ items[3].tag }}</span>
      </div>
      <div class="kpi-val tnum">{{ items[3].value }}</div>
      <div class="kpi-sub mono tnum trunc">{{ items[3].sub }}</div>
    </div>
  </div>
</template>

<style scoped>
.kpi-subgrid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
}
.kpi-card {
  padding: 14px 18px;
  gap: 6px;
}
.kpi-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  color: var(--ink-muted);
  font-weight: 600;
}
.kpi-val {
  font-size: 24px;
  font-weight: 700;
  line-height: 1.2;
  letter-spacing: -0.02em;
}
.kpi-sub {
  font-size: 12px;
  color: var(--ink-faint);
}
@media (max-width: 720px) {
  .kpi-subgrid {
    grid-template-columns: 1fr;
  }
}
</style>
