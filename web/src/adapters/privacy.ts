// Pure privacy-masking helpers for one-click screenshot redaction.

const FILE_EXT_RE = /\.(?:yaml|yml|json|conf|env|db|log|sh|go|ts|js|vue|css|html|md|txt|pem|crt|key)$/i

export function maskDomain(raw: string, active: boolean): string {
  if (!active || !raw) return raw
  const trimmed = raw.trim()
  if (!trimmed) return raw
  const parts = trimmed.split('.')
  if (parts.length <= 2) return '••••••.•••'
  return `${parts[0]}.••••••`
}

export function maskIpv4(raw: string, active: boolean): string {
  if (!active || !raw) return raw
  const parts = raw.trim().split('.')
  if (parts.length !== 4) return '•••.•••.•••.•••'
  if (parts[0] === '192' && parts[1] === '168') return '192.168.•••.•••'
  if (parts[0] === '10') return '10.•••.•••.•••'
  return '•••.•••.•••.•••'
}

export function maskIpv6(raw: string, active: boolean): string {
  if (!active || !raw) return raw
  const trimmed = raw.trim()
  if (!trimmed.includes(':')) return trimmed
  const bracketed = trimmed.startsWith('[') && trimmed.includes(']')
  const core = bracketed ? trimmed.slice(1, trimmed.indexOf(']')) : trimmed
  const suffixPort = bracketed && trimmed.slice(trimmed.indexOf(']') + 1).startsWith(':') ? ':••••' : ''
  const noZone = core.split('%')[0]
  if (noZone.includes('.')) {
    const out = '::ffff:•••.•••.•••.•••'
    return bracketed ? `[${out}]${suffixPort}` : out
  }
  const segs = noZone.split(':').filter((s) => s.length > 0 && /^[0-9a-fA-F]{1,4}$/.test(s))
  const prefix = segs.length >= 2 && !noZone.startsWith('::') ? segs.slice(0, 2).join(':') : ''
  const masked = prefix ? `${prefix}:••••:••••::••••` : '••••:••••::••••'
  return bracketed ? `[${masked}]${suffixPort}` : masked
}

export function maskHostPort(raw: string, active: boolean): string {
  if (!active || !raw) return raw
  const trimmed = raw.trim()
  if (trimmed.startsWith('[')) return maskIpv6(trimmed, true)
  const colonCount = (trimmed.match(/:/g) || []).length
  if (colonCount > 1) return maskIpv6(trimmed, true)
  const lastColon = trimmed.lastIndexOf(':')
  if (lastColon <= 0) return /^\d+\.\d+\.\d+\.\d+$/.test(trimmed) ? maskIpv4(trimmed, true) : maskDomain(trimmed, true)
  const host = trimmed.slice(0, lastColon)
  const port = trimmed.slice(lastColon + 1)
  if (!/^\d+$/.test(port)) return maskDomain(trimmed, true)
  const maskedHost = /^\d+\.\d+\.\d+\.\d+$/.test(host) ? maskIpv4(host, true) : maskDomain(host, true)
  return `${maskedHost}:••••`
}

export function maskUrl(raw: string, active: boolean): string {
  if (!active || !raw) return raw
  const trimmed = raw.trim()
  if (/^ss:\/\//i.test(trimmed)) return 'ss://••••••@•••.•••.•••.•••:••••#NetGate'
  try {
    const u = new URL(trimmed)
    const rawHost = u.hostname
    let hostMasked: string
    if (rawHost.includes(':')) {
      hostMasked = maskIpv6(rawHost, true)
      if (!hostMasked.startsWith('[')) hostMasked = `[${hostMasked}]`
    } else if (/^\d+\.\d+\.\d+\.\d+$/.test(rawHost)) {
      hostMasked = maskIpv4(rawHost, true)
    } else {
      hostMasked = maskDomain(rawHost, true)
    }
    const authPart = u.username || u.password ? '•••@' : ''
    const portPart = u.port ? ':••••' : ''
    const pathPart = u.pathname && u.pathname !== '/' ? '/•••' : ''
    const queryPart = u.search ? '?•••' : ''
    const hashPart = u.hash ? '#•••' : ''
    return `${u.protocol}//${authPart}${hostMasked}${portPart}${pathPart}${queryPart}${hashPart}`
  } catch {
    return '••••••'
  }
}

export function maskEmail(raw: string, active: boolean): string {
  if (!active || !raw) return raw
  const [name, domain] = raw.trim().split('@')
  if (!domain) return '••••••'
  const head = name.slice(0, 1) || '*'
  return `${head}***@••••••`
}

export function maskSecretId(raw: string, active: boolean): string {
  if (!active || !raw) return raw
  const trimmed = raw.trim()
  if (trimmed.length <= 2) return '••••'
  return `••••••••${trimmed.slice(-2)}`
}

const FULL_URL_RE = /\b(?:https?|ss):\/\/[^\s"'`<>()[\]]+(?:\[[^\]]+\][^\s"'`<>()]*)?/gi
const BRACKET_V6_RE = /\[[0-9a-fA-F:.]+(?:%[A-Za-z0-9_.-]+)?\](?::\d{1,5})?/g
const IPV6_TOKEN_RE = /(?<![0-9a-fA-F:])(?:(?:[0-9a-fA-F]{1,4}:){1,7}:(?:[0-9a-fA-F]{1,4}(?::[0-9a-fA-F]{1,4})*)?|::(?:ffff:)?(?:\d{1,3}\.){3}\d{1,3}|::(?:[0-9a-fA-F]{1,4}(?::[0-9a-fA-F]{1,4})*)|(?:[0-9a-fA-F]{1,4}:){3,7}[0-9a-fA-F]{1,4})(?:%[A-Za-z0-9_.-]+)?/gi

export function maskFreeText(raw: string, active: boolean): string {
  if (!active || !raw) return raw
  return raw
    .replace(FULL_URL_RE, (m) => maskUrl(m, true))
    .replace(/\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b/g, (m) => maskEmail(m, true))
    .replace(BRACKET_V6_RE, (m) => maskIpv6(m, true))
    .replace(IPV6_TOKEN_RE, (m) => maskIpv6(m, true))
    .replace(/\b(?:\d{1,3}\.){3}\d{1,3}(?::\d{1,5})?\b/g, (m) => (m.includes(':') ? maskHostPort(m, true) : maskIpv4(m, true)))
    .replace(/(?:\*\.)?(?:[a-zA-Z0-9-]+\.)+[a-zA-Z]{2,}(?::\d{1,5})?/g, (m) => {
      if (FILE_EXT_RE.test(m)) return m
      const [host, port] = m.split(':')
      const masked = maskDomain(host, true)
      return port ? `${masked}:••••` : masked
    })
}
