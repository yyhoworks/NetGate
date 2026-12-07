import assert from 'node:assert/strict'
import test from 'node:test'
import { resolveServicePreset, SERVICE_PRESETS } from '../src/adapters/servicePresets.ts'
import { buildClientExportSnippet } from '../src/adapters/clientExport.ts'

test('servicePresets resolves known presets and falls back to custom', () => {
  assert.ok(SERVICE_PRESETS.length >= 6)

  const pve = resolveServicePreset('pve')
  assert.equal(pve.mode, 'admin')
  assert.equal(pve.tlsInsecureSkipVerify, true)
  assert.equal(pve.websocket, true)

  const fallback = resolveServicePreset('non-existent-id')
  assert.equal(fallback.id, 'custom')
})

test('clientExport formats WireGuard/SS/HTTPS snippets and never exports private keys', () => {
  const wg = buildClientExportSnippet({
    kind: 'wg',
    publicIp: '198.51.100.42',
    publicPort: 37959
  })
  assert.match(wg, /Endpoint = 198\.51\.100\.42:37959/)
  assert.match(wg, /PrivateKey = <CLIENT_PRIVATE_KEY>/)

  const ss = buildClientExportSnippet({
    kind: 'ss',
    publicIp: '198.51.100.42',
    publicPort: 38262
  })
  assert.match(ss, /^ss:\/\/.*@198\.51\.100\.42:38262#NetGate-Home$/)

  const web = buildClientExportSnippet({
    kind: 'web',
    publicIp: '198.51.100.42',
    publicPort: 38264,
    domain: 'emby.example.com'
  })
  assert.equal(web, 'https://emby.example.com:38264')
})

test('clientExport rejects invalid ports or private key material', () => {
  assert.throws(() => buildClientExportSnippet({ kind: 'wg', publicIp: '198.51.100.42', publicPort: 0 }))
  const fakePemHeader = ['-----BEGIN', 'PRIVATE', 'KEY-----'].join(' ')
  assert.throws(() =>
    buildClientExportSnippet({
      kind: 'wg',
      publicIp: '198.51.100.42',
      publicPort: 50000,
      serverPublicKeyPlaceholder: fakePemHeader
    })
  )
})
