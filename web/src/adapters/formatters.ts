export interface ProxyLike {
  name: string
  host: string
  extraHosts?: string[]
  enabled: boolean
  tempRemainingSec: number
}

export type ProxyFilter = 'all' | 'on' | 'temp' | 'off'

export function formatCountdown(seconds: number): string {
  const safe = Math.max(0, Math.floor(seconds))
  const m = String(Math.floor(safe / 60)).padStart(2, '0')
  const s = String(safe % 60).padStart(2, '0')
  return `${m}:${s}`
}

export function countActiveProxies(items: readonly ProxyLike[]): number {
  return items.filter((p) => p.enabled || p.tempRemainingSec > 0).length
}

export function certScaleRatio(daysRemaining: number, cycleDays = 90): number {
  if (cycleDays <= 0 || daysRemaining <= 0) return 0
  return Math.min(1, Number((daysRemaining / cycleDays).toFixed(3)))
}

export function filterProxies<T extends ProxyLike>(
  items: readonly T[],
  filter: ProxyFilter,
  query: string
): T[] {
  const q = query.trim().toLowerCase()
  return items.filter((p) => {
    if (filter === 'on' && !p.enabled) return false
    if (filter === 'temp' && p.tempRemainingSec <= 0) return false
    if (filter === 'off' && (p.enabled || p.tempRemainingSec > 0)) return false
    if (q) {
      const hitExtra = (p.extraHosts ?? []).some((h) => h.toLowerCase().includes(q))
      if (!(p.name.toLowerCase().includes(q) || p.host.toLowerCase().includes(q) || hitExtra)) return false
    }
    return true
  })
}
