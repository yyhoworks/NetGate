// Go Backend Anti-Spaghetti Guardrail Checker
// Enforces 350 soft / 550 hard line limit on non-test Go source files.
import { existsSync, readdirSync, readFileSync, statSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const HARD = 550
const SOFT = 350

function walk(dir, acc = []) {
  if (!existsSync(dir)) return acc
  for (const name of readdirSync(dir)) {
    if (name === '.git' || name === 'node_modules' || name === 'dist') continue
    const full = path.join(dir, name)
    if (statSync(full).isDirectory()) walk(full, acc)
    else if (full.endsWith('.go') && !full.endsWith('_test.go')) acc.push(full)
  }
  return acc
}

const files = [...walk(path.join(root, 'cmd')), ...walk(path.join(root, 'internal'))]
const errors = []
const warnings = []

for (const file of files) {
  const rp = path.relative(root, file).replace(/\\/g, '/')
  const lines = readFileSync(file, 'utf8').replace(/\r?\n$/, '').split(/\r?\n/).length
  if (lines > HARD) {
    errors.push(`[GO-LINE-LIMIT] ${rp} has ${lines} lines (max allowed: ${HARD}). Split by responsibility.`)
  } else if (lines > SOFT) {
    warnings.push(`[GO-LINE-SOFT] ${rp} has ${lines} lines (soft target <= ${SOFT}).`)
  }
}

for (const w of warnings) console.log(`  ! ${w}`)
if (errors.length > 0) {
  console.error(`Go Guardrail check FAILED (${errors.length}):`)
  for (const e of errors) console.error(`  x ${e}`)
  process.exit(1)
}
console.log(`Go Guardrail check PASSED (${files.length} Go source files audited, 0 violations).`)
