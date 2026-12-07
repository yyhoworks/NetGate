<script setup lang="ts">
defineProps<{
  title: string
  subtitle: string
}>()
</script>

<template>
  <div class="card">
    <h2 class="title">{{ title }}</h2>
    <p class="faint">{{ subtitle }}</p>
  </div>
</template>

<style scoped>
.title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
}
p {
  margin: 0;
}
</style>
