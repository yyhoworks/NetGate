import path from 'node:path'

const IMPORT_RE = /(?:import|export)\s+(?:[^'";]+\s+from\s+)?['"]([^'"]+)['"]|import\(\s*['"]([^'"]+)['"]\s*\)/g
const EXT_CANDIDATES = ['', '.ts', '.vue', '.css', '/index.ts']

function resolveLocal(fromFile, spec, allFiles) {
  if (!spec.startsWith('.')) return null
  const base = path.posix.normalize(path.posix.join(path.posix.dirname(fromFile), spec))
  for (const ext of EXT_CANDIDATES) {
    const candidate = base + ext
    if (allFiles.has(candidate)) return candidate
  }
  return null
}

export function findOrphanModules(sources, entryFiles) {
  const allFiles = new Set(sources.keys())
  const visited = new Set()
  const queue = entryFiles.filter((f) => allFiles.has(f))

  for (const entry of queue) visited.add(entry)

  while (queue.length > 0) {
    const current = queue.shift()
    const content = sources.get(current) || ''
    for (const match of content.matchAll(IMPORT_RE)) {
      const spec = match[1] || match[2]
      const target = resolveLocal(current, spec, allFiles)
      if (target && !visited.has(target)) {
        visited.add(target)
        queue.push(target)
      }
    }
  }

  return [...allFiles].filter((file) => !visited.has(file)).sort()
}
