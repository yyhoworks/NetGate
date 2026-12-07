// NetGate Anti-Spaghetti Guardrail Checker (`npm run guard`)
// Enforces docs/ARCHITECTURE.md & docs/ENGINEERING-RULES.md automatically.
import { existsSync, readdirSync, readFileSync, statSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { findOrphanModules } from './orphan-modules.mjs'
import { auditViContract } from './vi-guard.mjs'

const workspace = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const srcDir = path.join(workspace, 'src')
const testsDir = path.join(workspace, 'tests')

const HARD_LINE_LIMIT = 550
const SOFT_LINE_LIMIT = 350

const ENTRY_FILES = [
  'src/main.ts',
  'src/env.d.ts'
]

const GENERATED_FILES = new Set([
  'src/api/schema.ts'
])

const ALLOWED_RAW_FETCH = new Set([
  'src/api/client.ts'
])

function walk(dir, acc = []) {
  if (!existsSync(dir)) return acc
  for (const entry of readdirSync(dir)) {
    const full = path.join(dir, entry)
    if (statSync(full).isDirectory()) walk(full, acc)
    else acc.push(full)
  }
  return acc
}

const rel = (abs) => path.relative(workspace, abs).replace(/\\/g, '/')
const errors = []
const warnings = []

const sources = new Map(
  walk(srcDir)
    .filter((file) => /\.(vue|ts|css)$/.test(file))
    .map((file) => [rel(file), readFileSync(file, 'utf8')])
)

const testContents = walk(testsDir)
  .filter((f) => f.endsWith('.test.mjs'))
  .map((f) => readFileSync(f, 'utf8'))
  .join('\n')

for (const [rp, content] of sources) {
  const lines = content.replace(/\r?\n$/, '').split(/\r?\n/).length

  // 1. File size budget (.vue and .ts)
  if (/\.(vue|ts)$/.test(rp) && !GENERATED_FILES.has(rp)) {
    if (lines > HARD_LINE_LIMIT) {
      errors.push(`[LINE-LIMIT] ${rp} has ${lines} lines (max allowed: ${HARD_LINE_LIMIT}). Split into widgets/adapters.`)
    } else if (lines > SOFT_LINE_LIMIT) {
      warnings.push(`[LINE-SOFT] ${rp} has ${lines} lines (soft target <= ${SOFT_LINE_LIMIT}).`)
    }
  }

  // 2. Five-layer unidirectional dependency rules
  const imports = [...content.matchAll(/from\s+['"]([^'"]+)['"]/g)].map((m) => m[1])
  if (rp.startsWith('src/theme/')) {
    for (const imp of imports) {
      if (/(?:^|\/)(api|composables|adapters|pages)(?:\/|$)/.test(imp)) {
        errors.push(`[LAYER] ${rp} (theme) must not import business layer "${imp}".`)
      }
    }
  }
  if (rp.startsWith('src/widgets/')) {
    for (const imp of imports) {
      if (/(?:^|\/)(api|composables|adapters|pages)(?:\/|$)/.test(imp)) {
        errors.push(`[LAYER] ${rp} (widget) must not import stateful/API layer "${imp}". Pass data via props.`)
      }
    }
  }

  // 3. No raw fetch() outside src/api/client.ts
  if (/\.(vue|ts)$/.test(rp) && !ALLOWED_RAW_FETCH.has(rp)) {
    if (/\bfetch\s*\(/.test(content)) {
      errors.push(`[RAW-FETCH] ${rp} calls fetch() directly. Route API calls through src/api/client.ts.`)
    }
  }

  // 4. Every adapter module must have unit test coverage
  if (rp.startsWith('src/adapters/') && rp.endsWith('.ts') && !rp.endsWith('/index.ts')) {
    const modName = path.basename(rp, '.ts')
    if (!testContents.includes(modName)) {
      errors.push(`[ADAPTER-TEST] ${rp} has no matching unit test in tests/*.test.mjs referencing "${modName}".`)
    }
  }
}

// 5. Orphan module detection (replace-and-retire enforcement)
for (const file of findOrphanModules(sources, ENTRY_FILES)) {
  errors.push(`[ORPHAN-MODULE] ${file} is unreachable from ENTRY_FILES. Delete retired code or wire it cleanly.`)
}

// 6. Solid VI & token audit
for (const err of auditViContract(sources)) {
  errors.push(err)
}

if (warnings.length > 0) {
  console.log(`Guardrail warnings (${warnings.length}):`)
  for (const w of warnings) console.log(`  ! ${w}`)
}

if (errors.length > 0) {
  console.error(`\nNetGate Guardrail check FAILED (${errors.length} violation(s)):`)
  for (const e of errors) console.error(`  x ${e}`)
  process.exit(1)
}

console.log(`NetGate Guardrail check PASSED (${sources.size} source files audited, 0 violations).`)
