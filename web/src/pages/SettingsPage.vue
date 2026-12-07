<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { getSettings, saveSettings, type SettingsPayload } from '../api/client'
import { useUnsavedGuard } from '../composables/useUnsavedGuard'
import { useToast } from '../composables/useToast'

const { showToast } = useToast()

const activeTab = ref<'creds' | 'notify' | 'engines' | 'backup'>('creds')
const form = ref<SettingsPayload>({
  ikuaiEndpoint: 'http://192.168.1.1',
  webhookUrl: 'https://hook.example.test/port-sync',
  telegramProxyUrl: 'http://192.168.1.3:7890',
  ddnsIntervalSec: 300,
  cloudflareTokenConfigured: false
})
const dirty = ref(false)
const saving = ref(false)

useUnsavedGuard(() => dirty.value)

async function load() {
  try {
    form.value = await getSettings()
    dirty.value = false
  } catch (err) {
    showToast(err instanceof Error ? err.message : '加载设置失败')
  }
}

async function onSave() {
  saving.value = true
  try {
    form.value = await saveSettings(form.value)
    dirty.value = false
    showToast('系统设置已原子保存至 SQLite')
  } catch (err) {
    showToast(err instanceof Error ? err.message : '保存设置失败')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="settings-wrap">
    <div class="tabs">
      <button type="button" :class="{ on: activeTab === 'creds' }" @click="activeTab = 'creds'">集成凭据</button>
      <button type="button" :class="{ on: activeTab === 'notify' }" @click="activeTab = 'notify'">通知渠道</button>
      <button type="button" :class="{ on: activeTab === 'engines' }" @click="activeTab = 'engines'">引擎升级</button>
      <button type="button" :class="{ on: activeTab === 'backup' }" @click="activeTab = 'backup'">备份恢复</button>
    </div>

    <div v-if="dirty" class="dirty-bar">
      <span>当前页面有尚未保存的更改（离开前将由 unsavedGuard 拦截确认）</span>
      <div class="dirty-acts">
        <button type="button" class="btn sm subtle" @click="load">放弃更改</button>
        <button type="button" class="btn sm pri" :disabled="saving" @click="onSave">保存设置</button>
      </div>
    </div>

    <div v-if="activeTab === 'creds'" class="card">
      <div class="card-hd">
        <h2>集成凭据（窄表单锁宽 520px）</h2>
        <div class="sp" />
        <span class="tag pill" :class="form.cloudflareTokenConfigured ? 'ok' : 'warn'">
          {{ form.cloudflareTokenConfigured ? 'CF_API_TOKEN 已注入' : '待配置环境变量 CF_API_TOKEN' }}
        </span>
      </div>

      <div class="form-narrow">
        <label class="field">
          <span>爱快路由器地址（静态 DNAT 联动）</span>
          <input v-model="form.ikuaiEndpoint" class="inp mono" @input="dirty = true" />
        </label>
        <label class="field">
          <span>跳板机 Webhook 回调</span>
          <input v-model="form.webhookUrl" class="inp mono" @input="dirty = true" />
        </label>
        <label class="field">
          <span>ddns-go 同步间隔（秒，60–3600）</span>
          <input v-model.number="form.ddnsIntervalSec" type="number" min="60" max="3600" class="inp mono tnum" @input="dirty = true" />
        </label>
        <div class="actions">
          <button type="button" class="btn pri" :disabled="!dirty || saving" @click="onSave">保存设置</button>
        </div>
      </div>
    </div>

    <div v-else-if="activeTab === 'notify'" class="card">
      <div class="card-hd"><h2>通知渠道</h2></div>
      <div class="form-narrow">
        <label class="field">
          <span>Telegram Bot 代理地址</span>
          <input v-model="form.telegramProxyUrl" class="inp mono" @input="dirty = true" />
        </label>
        <div class="actions">
          <button type="button" class="btn pri" :disabled="!dirty || saving" @click="onSave">保存设置</button>
        </div>
      </div>
    </div>

    <div v-else-if="activeTab === 'engines'" class="card">
      <div class="card-hd"><h2>上游三内核独立升级（Phase 1C 接入原子替换）</h2></div>
      <div class="hairline-row"><span><strong>Caddy</strong> <span class="mono faint">v2.11.9</span></span><span class="tag ok">已解耦</span></div>
      <div class="hairline-row"><span><strong>Natter</strong> <span class="mono faint">2.2.1</span></span><span class="tag ok">已解耦</span></div>
      <div class="hairline-row"><span><strong>ddns-go</strong> <span class="mono faint">v6.18.0</span></span><span class="tag ok">已解耦</span></div>
    </div>

    <div v-else class="card">
      <div class="card-hd"><h2>版本化快照（/opt/netgate/backup/）</h2></div>
      <div class="tile">
        <strong>原子回滚保障</strong>
        <span class="faint">升级或重大配置变更前自动归档 SQLite 与旧二进制，故障可秒级回滚。</span>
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
.dirty-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  background: var(--warn-soft);
  color: var(--warn);
  border-radius: 14px;
  padding: 10px 14px;
  font-size: 12.5px;
  font-weight: 500;
}
.dirty-acts {
  display: flex;
  gap: 8px;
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
