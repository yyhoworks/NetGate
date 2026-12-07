<script setup lang="ts">
import { ref } from 'vue'
import { useUnsavedGuard } from '../composables/useUnsavedGuard'

const activeTab = ref<'creds' | 'notify' | 'engines' | 'backup'>('creds')
const ikuaiEndpoint = ref('http://192.168.1.1')
const dirty = ref(false)

useUnsavedGuard(() => dirty.value)

function save() {
  dirty.value = false
}
</script>

<template>
  <div class="settings-wrap">
    <div class="tabs">
      <button type="button" :class="{ on: activeTab === 'creds' }" @click="activeTab = 'creds'">集成凭据</button>
      <button type="button" :class="{ on: activeTab === 'notify' }" @click="activeTab = 'notify'">通知渠道</button>
      <button type="button" :class="{ on: activeTab === 'engines' }" @click="activeTab = 'engines'">引擎升级</button>
      <button type="button" :class="{ on: activeTab === 'backup' }" @click="activeTab = 'backup'">备份恢复</button>
    </div>

    <div class="card">
      <div class="form-narrow">
        <label class="field">
          <span>爱快路由器地址（窄表单锁宽 520px）</span>
          <input v-model="ikuaiEndpoint" class="inp mono" @input="dirty = true" />
        </label>
        <div class="actions">
          <button type="button" class="btn pri" :disabled="!dirty" @click="save">保存设置</button>
          <span v-if="dirty" class="tag warn pill">有未保存更改</span>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.settings-wrap {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 12px;
  font-weight: 600;
  color: var(--ink-muted);
}
.actions {
  display: flex;
  align-items: center;
  gap: 10px;
}
</style>
