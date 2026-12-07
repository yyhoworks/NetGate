<script setup lang="ts">
import { onMounted, ref } from 'vue'
import {
  getSettings,
  listDdnsRecords,
  previewDdnsConfig,
  saveSettings,
  syncDdns,
  type ConfigPreview,
  type DdnsRecord,
  type SettingsPayload
} from '../api/client'
import { useToast } from '../composables/useToast'

const { showToast } = useToast()
const syncedAt = ref('--:--')
const localIpv6 = ref('')
const records = ref<DdnsRecord[]>([])
const preview = ref<ConfigPreview | null>(null)
const settings = ref<SettingsPayload | null>(null)
const ipv6DomainsText = ref('')
const ipv4DomainsText = ref('')
const saving = ref(false)

function parseDomains(raw: string): string[] {
  return raw
    .split(/[\s,]+/)
    .map((s) => s.trim().toLowerCase())
    .filter(Boolean)
}

async function load() {
  try {
    const [res, cfg] = await Promise.all([listDdnsRecords(), getSettings()])
    syncedAt.value = res.syncedAt
    localIpv6.value = res.localIpv6
    records.value = res.items
    settings.value = cfg
    ipv6DomainsText.value = (cfg.ddnsIpv6Domains ?? []).join('\n')
    ipv4DomainsText.value = (cfg.ddnsIpv4Domains ?? []).join('\n')
  } catch (err) {
    showToast(err instanceof Error ? err.message : '加载 DDNS 配置失败')
  }
}

async function onSaveDdns() {
  if (!settings.value) return
  saving.value = true
  try {
    const payload: SettingsPayload = {
      ...settings.value,
      ddnsIpv6Domains: parseDomains(ipv6DomainsText.value),
      ddnsIpv4Domains: parseDomains(ipv4DomainsText.value),
      cloudflareToken: '',
      telegramBotToken: ''
    }
    const saved = await saveSettings(payload)
    settings.value = saved
    ipv6DomainsText.value = saved.ddnsIpv6Domains.join('\n')
    ipv4DomainsText.value = saved.ddnsIpv4Domains.join('\n')
    await load()
    showToast('DDNS 域名与任务配置已保存，已热写入 ddns-go.yaml')
  } catch (err) {
    showToast(err instanceof Error ? err.message : '保存 DDNS 配置失败')
  } finally {
    saving.value = false
  }
}

async function onSync(mode: 'sync' | 'diff') {
  try {
    const res = await syncDdns(mode)
    await load()
    showToast(res.message)
  } catch (err) {
    showToast(err instanceof Error ? err.message : '同步失败')
  }
}

async function openPreview() {
  try {
    preview.value = await previewDdnsConfig()
  } catch (err) {
    showToast(err instanceof Error ? err.message : '加载配置预览失败')
  }
}

onMounted(load)
</script>

<template>
  <div class="ddns-wrap">
    <div v-if="settings" class="card">
      <div class="card-hd">
        <h2>DDNS 域名与任务配置（ddns-go · Cloudflare）</h2>
        <div class="sp" />
        <span class="tag pill" :class="settings.cloudflareTokenConfigured ? 'ok' : 'warn'">
          {{ settings.cloudflareTokenConfigured ? 'CF Token 就绪' : '请先在系统设置填 CF Token' }}
        </span>
        <button type="button" class="btn sm subtle" @click="openPreview">查看 ddns-go.yaml</button>
        <button type="button" class="btn sm pri" :disabled="saving" @click="onSaveDdns">
          {{ saving ? '保存中...' : '保存并生成配置' }}
        </button>
      </div>

      <div class="tile ip-bar">
        <span>当前网卡 <code class="mono">{{ settings.netInterface }}</code> 探测到的公网 IPv6：</span>
        <strong class="mono tnum">{{ localIpv6 }}</strong>
      </div>

      <div class="ddns-grid">
        <div class="cfg-box">
          <div class="box-hd">
            <strong>IPv6 (AAAA) 同步任务</strong>
            <label class="chk-inline">
              <input v-model="settings.ddnsIpv6Enabled" type="checkbox" />
              <span>启用</span>
            </label>
          </div>
          <label class="field">
            <span>解析域名列表（每行一个，支持泛域名 *.example.com）</span>
            <textarea
              v-model="ipv6DomainsText"
              rows="3"
              class="inp mono area"
              placeholder="*.example.com&#10;*.ipv6.example.com"
            />
          </label>
          <div class="two-col">
            <label class="field">
              <span>获取方式</span>
              <select v-model="settings.ddnsIpv6GetType" class="inp">
                <option value="netInterface">通过本机网卡</option>
                <option value="url">通过公网接口 URL</option>
              </select>
            </label>
            <label class="field">
              <span>{{ settings.ddnsIpv6GetType === 'netInterface' ? '网卡名' : '查询 URL' }}</span>
              <input
                v-if="settings.ddnsIpv6GetType === 'netInterface'"
                v-model="settings.netInterface"
                class="inp mono"
                placeholder="eth0"
              />
              <input v-else v-model="settings.ddnsIpv6Url" class="inp mono" placeholder="https://6.ipw.cn" />
            </label>
          </div>
          <label class="field">
            <span>IPv6 匹配规则（ddns-go ipv6reg，例如 @1 取第 1 个公网地址）</span>
            <input v-model="settings.ddnsIpv6Reg" class="inp mono" placeholder="@1" />
          </label>
        </div>

        <div class="cfg-box">
          <div class="box-hd">
            <strong>IPv4 (A) 同步任务（CGNAT 下建议关闭，交由 Natter 写 A/TXT）</strong>
            <label class="chk-inline">
              <input v-model="settings.ddnsIpv4Enabled" type="checkbox" />
              <span>启用</span>
            </label>
          </div>
          <label class="field">
            <span>解析域名列表（每行一个）</span>
            <textarea
              v-model="ipv4DomainsText"
              rows="3"
              class="inp mono area"
              placeholder="留空或填写需要同步公网 IPv4 的域名"
            />
          </label>
          <div class="two-col">
            <label class="field">
              <span>获取方式</span>
              <select v-model="settings.ddnsIpv4GetType" class="inp">
                <option value="url">通过公网接口 URL</option>
                <option value="netInterface">通过本机网卡</option>
              </select>
            </label>
            <label class="field">
              <span>查询 URL</span>
              <input v-model="settings.ddnsIpv4Url" class="inp mono" placeholder="https://4.ipw.cn" />
            </label>
          </div>
          <div class="two-col">
            <label class="field">
              <span>DNS TTL（秒，60–86400）</span>
              <input v-model.number="settings.ddnsTtl" type="number" min="60" max="86400" class="inp mono tnum" />
            </label>
            <label class="field">
              <span>同步周期（秒，60–3600）</span>
              <input v-model.number="settings.ddnsIntervalSec" type="number" min="60" max="3600" class="inp mono tnum" />
            </label>
          </div>
        </div>
      </div>
    </div>

    <div class="card">
      <div class="card-hd">
        <h2>Cloudflare 解析记录总览（{{ records.length }} 条）</h2>
        <div class="sp" />
        <span class="faint mono tnum">最近检查 {{ syncedAt }}</span>
        <button type="button" class="btn sm subtle" @click="onSync('diff')">远端对账</button>
        <button type="button" class="btn sm pri" @click="onSync('sync')">立即写入 ddns-go</button>
      </div>
      <div v-for="rec in records" :key="`${rec.recordType}-${rec.host}-${rec.source}`" class="hairline-row">
        <span class="tag" :class="rec.recordType === 'AAAA' ? 'info' : 'ok'">{{ rec.recordType }}</span>
        <div class="rec-mid">
          <div class="mono strong-txt">{{ rec.host }}</div>
          <div class="mono faint tnum">{{ rec.value }}</div>
        </div>
        <span class="tag">{{ rec.source }}</span>
        <span class="tag pill" :class="rec.inSync ? 'ok' : 'warn'">{{ rec.inSync ? '一致' : '待同步' }}</span>
      </div>
    </div>

    <div v-if="preview" class="preview-backdrop" @click.self="preview = null">
      <div class="preview-modal" role="dialog" aria-modal="true">
        <div class="card-hd">
          <h2>已生成 ddns-go.yaml（凭据已自动脱敏）</h2>
          <div class="sp" />
          <button type="button" class="btn sm subtle" @click="preview = null">关闭</button>
        </div>
        <pre class="preview-code mono">{{ preview.content }}</pre>
      </div>
    </div>
  </div>
</template>

<style scoped>
.ddns-wrap {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.ip-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
}
.ddns-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}
@media (max-width: 960px) {
  .ddns-grid {
    grid-template-columns: 1fr;
  }
}
.cfg-box {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 14px;
  background: var(--fill);
  border-radius: var(--r-tile);
}
.box-hd {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 13px;
}
.chk-inline {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12.5px;
  cursor: pointer;
}
.two-col {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}
.field {
  display: flex;
  flex-direction: column;
  gap: 5px;
  font-size: 12px;
  font-weight: 600;
  color: var(--ink-muted);
}
.area {
  resize: vertical;
  min-height: 64px;
  line-height: 1.45;
}
.rec-mid {
  flex: 1;
  min-width: 0;
}
.strong-txt {
  font-weight: 600;
}
.preview-backdrop {
  position: fixed;
  inset: 0;
  background: var(--backdrop);
  z-index: 45;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}
.preview-modal {
  width: 100%;
  max-width: 660px;
  max-height: 82vh;
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: var(--r-modal);
  box-shadow: var(--shadow-pop);
  padding: 18px 20px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.preview-code {
  margin: 0;
  background: var(--fill);
  border-radius: var(--r-tile);
  padding: 14px;
  overflow: auto;
  font-size: 12px;
  line-height: 1.5;
}
</style>
