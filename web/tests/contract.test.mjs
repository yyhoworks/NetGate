import assert from 'node:assert/strict'
import { existsSync, readFileSync } from 'node:fs'
import path from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'

const webDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const repoRoot = path.resolve(webDir, '..')

test('OpenAPI spec and generated schema exist and stay aligned', () => {
  const specPath = path.join(repoRoot, 'docs', 'api', 'openapi.yaml')
  const schemaPath = path.join(webDir, 'src', 'api', 'schema.ts')
  assert.ok(existsSync(specPath), 'docs/api/openapi.yaml must exist')
  assert.ok(existsSync(schemaPath), 'src/api/schema.ts must be generated via npm run gen:api')

  const schema = readFileSync(schemaPath, 'utf8')
  assert.match(schema, /"\/health"/)
  assert.match(schema, /"\/overview"/)
  assert.match(schema, /"\/proxies"/)
})
