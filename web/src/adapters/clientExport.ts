export interface TunnelExportInput {
  kind: 'wg' | 'ss' | 'web'
  publicIp: string
  publicPort: number
  domain?: string
  serverPublicKeyPlaceholder?: string
  lanCidr?: string
}

const FORBIDDEN_KEY_PATTERN = /BEGIN\s+(?:RSA\s+|EC\s+|OPENSSH\s+)?PRIVATE\s+KEY/i

export function buildClientExportSnippet(input: TunnelExportInput): string {
  if (!input.publicIp || input.publicPort <= 0 || input.publicPort > 65535) {
    throw new Error('Invalid public endpoint for client export')
  }

  let output = ''
  if (input.kind === 'wg') {
    const pubKey = input.serverPublicKeyPlaceholder || '<SERVER_PUBLIC_KEY>'
    const cidr = input.lanCidr || '192.168.1.0/24'
    output = [
      '[Interface]',
      '# 安全红线：服务端绝不导出私钥，请在客户端填写本机私钥',
      'PrivateKey = <CLIENT_PRIVATE_KEY>',
      'Address = 10.66.66.2/32',
      '',
      '[Peer]',
      `PublicKey = ${pubKey}`,
      `Endpoint = ${input.publicIp}:${input.publicPort}`,
      `AllowedIPs = ${cidr}`,
      'PersistentKeepalive = 25'
    ].join('\n')
  } else if (input.kind === 'ss') {
    output = `ss://<BASE64_METHOD_PASSWORD>@${input.publicIp}:${input.publicPort}#NetGate-Home`
  } else {
    const host = input.domain || 'emby.example.com'
    output = `https://${host}:${input.publicPort}`
  }

  if (FORBIDDEN_KEY_PATTERN.test(output)) {
    throw new Error('Refused to export private key material')
  }
  return output
}
