import createClient from 'openapi-fetch'
import type { components, paths } from './schema'

export type OverviewData = components['schemas']['OverviewResponse']
export type ProxyRule = components['schemas']['ProxyRule']
export type ProxyRuleInput = components['schemas']['ProxyRuleInput']
export type ProxyRulePatch = components['schemas']['ProxyRulePatch']
export type TunnelRule = components['schemas']['TunnelRule']
export type TunnelHookPayload = components['schemas']['TunnelHookPayload']
export type TunnelHookResult = components['schemas']['TunnelHookResult']
export type DdnsRecord = components['schemas']['DdnsRecord']
export type CertStatus = components['schemas']['CertStatus']
export type EngineStatus = components['schemas']['EngineStatus']
export type SettingsPayload = components['schemas']['SettingsPayload']
export type CaddyPreview = components['schemas']['CaddyPreviewResponse']
export type ConfigPreview = components['schemas']['ConfigPreviewResponse']
export type ActionResult = components['schemas']['ActionResult']
export type BackupSnapshot = components['schemas']['BackupSnapshot']
export type TunnelRuleInput = components['schemas']['TunnelRuleInput']
export type TunnelRulePatch = components['schemas']['TunnelRulePatch']
export type LuckyImportRequest = components['schemas']['LuckyImportRequest']
export type LuckyImportPreview = components['schemas']['LuckyImportPreview']
export type LuckyImportResult = components['schemas']['LuckyImportResult']

export const apiClient = createClient<paths>({
  baseUrl: './api/v1'
})

export async function fetchOverview(): Promise<OverviewData> {
  const { data, error } = await apiClient.GET('/overview')
  if (error || !data) throw new Error('无法加载仪表盘数据')
  return data
}

export async function listProxies(): Promise<ProxyRule[]> {
  const { data, error } = await apiClient.GET('/proxies')
  if (error || !data) throw new Error('无法加载反向代理列表')
  return data.items
}

export async function createProxy(body: ProxyRuleInput): Promise<ProxyRule> {
  const { data, error } = await apiClient.POST('/proxies', { body })
  if (error || !data) throw new Error('新增反向代理失败')
  return data
}

export async function updateProxy(id: string, body: ProxyRulePatch): Promise<ProxyRule> {
  const { data, error } = await apiClient.PATCH('/proxies/{id}', {
    params: { path: { id } },
    body
  })
  if (error || !data) throw new Error('更新反向代理失败')
  return data
}

export async function deleteProxy(id: string): Promise<void> {
  const { error } = await apiClient.DELETE('/proxies/{id}', {
    params: { path: { id } }
  })
  if (error) throw new Error('删除反向代理失败')
}

export async function tempOpenProxy(id: string, minutes: number): Promise<ProxyRule> {
  const { data, error } = await apiClient.POST('/proxies/{id}/temp-open', {
    params: { path: { id } },
    body: { minutes }
  })
  if (error || !data) throw new Error('切换临时放行失败')
  return data
}

export async function previewCaddyfile(): Promise<CaddyPreview> {
  const { data, error } = await apiClient.GET('/caddy/preview')
  if (error || !data) throw new Error('无法获取 Caddyfile 预览')
  return data
}

export async function listTunnels(): Promise<TunnelRule[]> {
  const { data, error } = await apiClient.GET('/tunnels')
  if (error || !data) throw new Error('无法加载打洞通道')
  return data.items
}

export async function createTunnel(body: TunnelRuleInput): Promise<TunnelRule> {
  const { data, error } = await apiClient.POST('/tunnels', { body })
  if (error || !data) throw new Error('新增打洞通道失败')
  return data
}

function errMsg(error: unknown, fallback: string): string {
  if (error && typeof error === 'object' && 'error' in error && typeof (error as { error: unknown }).error === 'string') {
    return (error as { error: string }).error
  }
  return fallback
}

export async function updateTunnel(id: string, body: TunnelRulePatch): Promise<TunnelRule> {
  const { data, error } = await apiClient.PATCH('/tunnels/{id}', {
    params: { path: { id } },
    body
  })
  if (error || !data) throw new Error(errMsg(error, '更新打洞通道失败'))
  return data
}

export async function deleteTunnel(id: string): Promise<void> {
  const { error } = await apiClient.DELETE('/tunnels/{id}', {
    params: { path: { id } }
  })
  if (error) throw new Error('删除打洞通道失败')
}

export async function reportTunnelEvent(body: TunnelHookPayload): Promise<TunnelHookResult> {
  const { data, error } = await apiClient.POST('/tunnels/hook', { body })
  if (error || !data) throw new Error('提交端口变动回调失败')
  return data
}

export async function listDdnsRecords(): Promise<{ syncedAt: string; localIpv6: string; items: DdnsRecord[] }> {
  const { data, error } = await apiClient.GET('/ddns/records')
  if (error || !data) throw new Error('无法加载 DDNS 记录')
  return data
}

export async function syncDdns(mode: 'sync' | 'diff'): Promise<ActionResult> {
  const { data, error } = await apiClient.POST('/ddns/sync', { body: { mode } })
  if (error || !data) throw new Error('DDNS 同步请求失败')
  return data
}

export async function previewDdnsConfig(): Promise<ConfigPreview> {
  const { data, error } = await apiClient.GET('/ddns/preview')
  if (error || !data) throw new Error('无法读取 ddns-go.yaml 预览')
  return data
}

export async function getCertStatus(): Promise<CertStatus> {
  const { data, error } = await apiClient.GET('/certs')
  if (error || !data) throw new Error('无法加载证书状态')
  return data
}

export async function renewCert(force: boolean): Promise<ActionResult> {
  const { data, error } = await apiClient.POST('/certs/renew', { body: { force } })
  if (error || !data) throw new Error('证书续期操作失败')
  return data
}

export async function getSettings(): Promise<SettingsPayload> {
  const { data, error } = await apiClient.GET('/settings')
  if (error || !data) throw new Error('无法加载系统设置')
  return data
}

export async function saveSettings(body: SettingsPayload): Promise<SettingsPayload> {
  const { data, error } = await apiClient.PUT('/settings', { body })
  if (error || !data) throw new Error(errMsg(error, '保存系统设置失败'))
  return data
}

export async function testCloudflare(): Promise<ActionResult> {
  const { data, error } = await apiClient.POST('/settings/test-cloudflare')
  if (error || !data) throw new Error(errMsg(error, 'Cloudflare 连通性测试失败'))
  return data
}

export async function testTelegram(): Promise<ActionResult> {
  const { data, error } = await apiClient.POST('/settings/test-telegram')
  if (error || !data) throw new Error(errMsg(error, 'Telegram 测试消息发送失败'))
  return data
}

export async function clearDemoRules(): Promise<ActionResult> {
  const { data, error } = await apiClient.POST('/system/clear-demo')
  if (error || !data) throw new Error(errMsg(error, '清空规则失败'))
  return data
}

export async function listEngines(): Promise<EngineStatus[]> {
  const { data, error } = await apiClient.GET('/engines')
  if (error || !data) throw new Error('无法加载引擎状态')
  return data.items
}

export async function checkEngineUpdate(name: 'caddy' | 'natter' | 'ddns-go'): Promise<ActionResult> {
  const { data, error } = await apiClient.POST('/engines/{name}/check', {
    params: { path: { name } }
  })
  if (error || !data) throw new Error('检查引擎更新失败')
  return data
}

export async function listBackups(): Promise<BackupSnapshot[]> {
  const { data, error } = await apiClient.GET('/backups')
  if (error || !data) throw new Error('无法加载快照列表')
  return data.items
}

export async function createBackup(note?: string): Promise<BackupSnapshot> {
  const { data, error } = await apiClient.POST('/backups', { body: { note } })
  if (error || !data) throw new Error('创建快照失败')
  return data
}

export async function restoreBackup(id: string): Promise<ActionResult> {
  const { data, error } = await apiClient.POST('/backups/{id}/restore', {
    params: { path: { id } }
  })
  if (error || !data) throw new Error('回滚快照失败')
  return data
}

export async function previewLuckyImport(body: LuckyImportRequest): Promise<LuckyImportPreview> {
  const { data, error } = await apiClient.POST('/import/lucky/preview', { body })
  if (error || !data) throw new Error('读取 Lucky 规则失败，请检查地址、安全入口与 OpenToken')
  return data
}

export async function applyLuckyImport(body: LuckyImportRequest): Promise<LuckyImportResult> {
  const { data, error } = await apiClient.POST('/import/lucky/apply', { body })
  if (error || !data) throw new Error('导入 Lucky 规则失败')
  return data
}
