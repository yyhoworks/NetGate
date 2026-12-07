import { readFileSync, writeFileSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const workspace = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const pkg = JSON.parse(readFileSync(path.join(workspace, 'package.json'), 'utf8'))

const manifest = {
  manifest_schema: 1,
  ui_version: `v${pkg.version}`,
  built_at: new Date().toISOString(),
  api_level: 1,
  requires_api_level: 1
}

const outPath = path.join(workspace, 'dist', 'ui-manifest.json')
writeFileSync(outPath, JSON.stringify(manifest, null, 2) + '\n', 'utf8')
console.log(`Wrote ${path.relative(workspace, outPath)} (api_level=${manifest.api_level})`)
