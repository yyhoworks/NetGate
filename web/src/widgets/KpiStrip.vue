<script setup lang="ts">
export interface KpiCardItem {
  label: string
  tag: string
  value: string
  sub: string
}

defineProps<{
  items: readonly KpiCardItem[]
}>()
</script>

<template>
  <div class="bento-row">
    <div v-for="item in items" :key="item.label" class="card kpi-card span-3">
      <div class="kpi-top">
        <span>{{ item.label }}</span>
        <span class="tag ok">{{ item.tag }}</span>
      </div>
      <div class="kpi-val tnum">{{ item.value }}</div>
      <div class="kpi-sub mono tnum">{{ item.sub }}</div>
    </div>
  </div>
</template>

<style scoped>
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
  font-weight: 500;
}
.kpi-val {
  font-size: 24px;
  font-weight: 600;
  line-height: 1.2;
  letter-spacing: -0.02em;
}
.kpi-sub {
  font-size: 12px;
  color: var(--ink-faint);
}
</style>
