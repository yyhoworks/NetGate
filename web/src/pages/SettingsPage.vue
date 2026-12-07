<script setup lang="ts">
import { onMounted, ref } from 'vue'
import {
  checkEngineUpdate,
  createBackup,
  getSettings,
  listBackups,
  listEngines,
  restoreBackup,
  saveSettings,
  type BackupSnapshot,
  type EngineStatus,
  type SettingsPayload
} from '../api/client'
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
const engines = ref<EngineStatus[]>([])
const backups = ref<BackupSnapshot[]>([])
const backupNote = ref('')
const dirty = ref(false)
const saving = ref(false)

useUnsavedGuard(() => dirty.value)

async function loadAll() {
  try {
    const [cfg, engs, snaps] = await Promise.all([getSettings(), listEngines(), listBackups()])
    form.value = cfg
    engines.value = engs
    backups.value = snaps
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

async function onCheckEngine(name: EngineStatus['name']) {
  try {
    const res = await checkEngineUpdate(name)
    showToast(res.message)
  } catch (err) {
    showToast(err instanceof Error ? err.message : '检查更新失败')
  }
}

async function onCreateBackup() {
  try {
    const snap = await createBackup(backupNote.value.trim() || '手动快照')
    backupNote.value = ''
    backups.value = await listBackups()
    showToast(`已创建快照 ${snap.id}`)
  } catch (err) {
    showToast(err instanceof Error ? err.message : '创建快照失败')
  }
}

async function onRestoreBackup(id: string) {
  if (!window.confirm(`确定回滚到快照 ${id} 吗？系统会自动先留存一份当前快照。`)) return
  try {
    const res = await restoreBackup(id)
    await loadAll()
    showToast(res.message)
  } catch (err) {
    showToast(err instanceof Error ? err.message : '回滚失败')
  }
}

function formatKB(bytes: number): string {
  return `${Math.max(1, Math.round(bytes / 1024))} KB`
}

onMounted(loadAll)
</script>

<template>
  <div class="settings-wrap">
    <div class="tabs">
      <button type="button" :class="{ on: activeTab === 'creds' }" @click="activeTab = 'creds'">集成凭据</button>
      <button type="button" :class="{ on: activeTab === 'notify' }" @click="activeTab = 'notify'">通知渠道</button>
      <button type="button" :class="{ on: activeTab === 'engines' }" @click="activeTab = 'engines'">引擎升级 ({{ engines.length }})</button>
      <button type="button" :class="{ on: activeTab === 'backup' }" @click="activeTab = 'backup'">备份恢复 ({{ backups.length }})</button>
    </div>

    <div v-if="dirty" class="dirty-bar">
      <span>当前页面有尚未保存的更改（离开前将由 unsavedGuard 拦截确认）</span>
      <div class="dirty-acts">
        <button type="button" class="btn sm subtle" @click="loadAll">放弃更改</button>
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
          <span>Telegram Bot 代理地址（仅通知流量走代理，不污染 STUN）</span>
          <input v-model="form.telegramProxyUrl" class="inp mono" @input="dirty = true" />
        </label>
        <div class="actions">
          <button type="button" class="btn pri" :disabled="!dirty || saving" @click="onSave">保存设置</button>
        </div>
      </div>
    </div>

    <div v-else-if="activeTab === 'engines'" class="card">
      <div class="card-hd">
        <h2>上游三内核独立升级（SHA-256 校验 + 失败自动回滚）</h2>
      </div>
      <div v-for="eng in engines" :key="eng.name" class="hairline-row">
        <div>
          <strong>{{ eng.name }}</strong>
          <span class="mono faint ver-gap">{{ eng.version }}</span>
          <span v-if="eng.binaryPath" class="mono faint ver-gap">{{ eng.binaryPath }}</span>
        </div>
        <div class="row-acts">
          <span class="tag pill" :class="eng.running ? 'ok' : 'warn'">{{ eng.running ? '正常' : '未运行' }}</span>
          <button type="button" class="btn sm ghost" @click="onCheckEngine(eng.name)">检查更新</button>
        </div>
      </div>
    </div>

    <div v-else class="card">
      <div class="card-hd">
        <h2>版本化快照（自动留存最近 20 份）</h2>
        <div class="sp" />
        <input v-model="backupNote" class="inp sm note-inp" placeholder="快照备注（可选）" />
        <button type="button" class="btn sm pri" @click="onCreateBackup">立即打快照</button>
      </div>

      <div v-if="backups.length === 0" class="tile">
        <strong>暂无快照</strong>
        <span class="faint">点击右上角「立即打快照」即可在线热备份 SQLite 与生成配置。</span>
      </div>

      <div v-for="snap in backups" :key="snap.id" class="hairline-row">
        <div class="snap-meta">
          <div class="mono strong-txt">{{ snap.id }}</div>
          <div class="faint">{{ snap.note }} · {{ snap.fileCount }} 个文件 · {{ formatKB(snap.sizeBytes) }}</div>
        </div>
        <button type="button" class="btn sm subtle" @click="onRestoreBackup(snap.id)">回滚</button>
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
.dirty-acts,
.row-acts,
.actions {
  display: flex;
  align-items: center;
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
.ver-gap {
  margin-left: 8px;
}
.note-inp {
  width: 180px;
}
.snap-meta {
  min-width: 0;
}
.strong-txt {
  font-weight: 600;
}
</style>
