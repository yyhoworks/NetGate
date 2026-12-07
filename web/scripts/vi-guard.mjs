// NetGate Solid Precision VI Guardrail Auditor
// Enforces DESIGN.md: pure Light/Dark semantic tokens, zero hardcoded #hex,
// zero !important, zero glassmorphism, zero low-opacity disabled rows.

export function auditViContract(sources) {
  const errors = []

  const tokenCss = sources.get('src/theme/tokens.css') || ''
  if (!tokenCss.includes(':root[data-theme="dark"]')) {
    errors.push('[VI-THEME] src/theme/tokens.css must define :root[data-theme="dark"] solid palette.')
  }
  if (/backdrop-filter\s*:/i.test(tokenCss)) {
    errors.push('[VI-NO-GLASS] src/theme/tokens.css must not enable glassmorphism backdrop-filter.')
  }

  for (const [rp, content] of sources) {
    const isUiScope = rp.startsWith('src/pages/') || rp.startsWith('src/widgets/')
    if (!isUiScope) continue

    const styleBlocks = rp.endsWith('.vue')
      ? [...content.matchAll(/<style[^>]*>([\s\S]*?)<\/style>/g)].map((m) => m[1])
      : rp.endsWith('.css')
        ? [content]
        : []

    for (const css of styleBlocks) {
      const cleaned = css.replace(/\/\*[\s\S]*?\*\//g, '')

      if (/#[0-9a-fA-F]{3,8}\b/.test(cleaned) || /\brgba?\s*\(/i.test(cleaned)) {
        errors.push(`[VI-HEX] ${rp} hardcodes a literal color. Consume semantic tokens from src/theme/tokens.css.`)
      }
      if (/!important\b/i.test(cleaned)) {
        errors.push(`[VI-IMPORTANT] ${rp} uses !important. Fix selector specificity cleanly instead.`)
      }
      if (/backdrop-filter\s*:/i.test(cleaned)) {
        errors.push(`[VI-NO-GLASS] ${rp} uses backdrop-filter. NetGate uses solid Light/Dark surfaces only.`)
      }
      if (/\.(?:off|is-off|disabled|row-disabled)[^{]*\{[^}]*opacity\s*:\s*0?\.[1-6]/i.test(cleaned)) {
        errors.push(`[VI-DISABLED-OPACITY] ${rp} dims disabled items with low opacity. Use Readable Disabled Rule (surface + strikethrough + tag).`)
      }
      if (/\.tile[^{]*\{[^}]*border\s*:\s*1px\s+solid/i.test(cleaned)) {
        errors.push(`[VI-NESTED-CARD] ${rp} puts a 1px solid border on .tile (card-in-card violation). Use tonal --fill/--fill2 stepping.`)
      }
    }
  }

  return errors
}
