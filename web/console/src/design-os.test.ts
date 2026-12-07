/// <reference types="node" />
// Keeps product/ (Design OS files) in step with the console code and theme.
import { existsSync, readFileSync, readdirSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, it, expect } from 'vitest'
import * as ts from 'typescript'

const ROOT = resolve(__dirname, '../../..')
const PRODUCT = resolve(ROOT, 'product')

// Top-level console route -> section directory (design D2). Setup and login render before the router.
const ROUTE_SECTIONS: Record<string, string> = {
  models: 'model-dashboard',
  providers: 'provider-management',
  config: 'config-and-benchmarks',
  settings: 'settings',
  analytics: 'analytics',
  users: 'auth',
}
const NON_ROUTE_SECTIONS = ['setup']
const REQUIRED_HEADINGS = ['## Purpose', '## User flows', '## UI elements', '## States', '## API', '## Accessibility']

function read(path: string): string {
  if (!existsSync(path)) throw new Error(`missing file: ${path.replace(ROOT + '/', '')}`)
  return readFileSync(path, 'utf8')
}

function sectionDirs(): string[] {
  const dir = resolve(PRODUCT, 'sections')
  if (!existsSync(dir)) throw new Error('missing directory: product/sections')
  return readdirSync(dir, { withFileTypes: true }).filter((e) => e.isDirectory()).map((e) => e.name)
}

function consoleRoutes(): string[] {
  const app = read(resolve(__dirname, 'App.tsx'))
  const inner = app.slice(app.indexOf('<AppShell'), app.indexOf('</AppShell>'))
  return [...inner.matchAll(/<Route path="([a-z][a-z-]*)"/g)].map((m) => m[1] as string)
}

/** Parses `oklch(58.5% 0.233 277.117)` (Tailwind) or `oklch(0.585 0.233 277.117)` (app.css) into numbers. */
function oklch(value: string): number[] {
  const m = value.match(/oklch\(\s*([\d.]+)(%?)\s+([\d.]+)\s+([\d.]+)\s*\)/)
  if (!m) throw new Error(`unparsable color: ${value}`)
  const l = m[2] === '%' ? Number(m[1]) / 100 : Number(m[1])
  return [l, Number(m[3]), Number(m[4])]
}

/** Neutral palette of the console: the Tailwind grey family its components use most. */
function consoleNeutral(): string {
  const counts = new Map<string, number>()
  const walk = (dir: string) => {
    for (const e of readdirSync(dir, { withFileTypes: true })) {
      const p = resolve(dir, e.name)
      if (e.isDirectory()) walk(p)
      else if (/\.tsx$/.test(e.name) && !/\.test\.tsx$/.test(e.name)) {
        for (const m of readFileSync(p, 'utf8').matchAll(/\b(?:bg|text|border)-(slate|gray|zinc|neutral|stone)-\d+/g)) {
          counts.set(m[1] as string, (counts.get(m[1] as string) ?? 0) + 1)
        }
      }
    }
  }
  walk(__dirname)
  return [...counts.entries()].sort((a, b) => b[1] - a[1])[0]?.[0] ?? ''
}

function cssVars(css: string, prefix: string): Map<string, string> {
  const out = new Map<string, string>()
  for (const m of css.matchAll(new RegExp(`--${prefix}-(\\w+):\\s*([^;]+);`, 'g'))) out.set(m[1] as string, (m[2] as string).trim())
  return out
}

describe('Design OS product files', () => {
  it('has the core files, each with a level-two heading', () => {
    const problems: string[] = []
    for (const f of ['product-overview.md', 'product-roadmap.md', 'data-model/data-model.md']) {
      try {
        if (!/^## /m.test(read(resolve(PRODUCT, f)))) problems.push(`product/${f}: no level-two heading`)
      } catch (e) {
        problems.push((e as Error).message)
      }
    }
    expect(problems).toEqual([])
  })

  it('maps every console route to a section with a spec.md', () => {
    const routes = consoleRoutes()
    expect(routes.length).toBeGreaterThan(0)
    const problems: string[] = []
    for (const route of routes) {
      const section = ROUTE_SECTIONS[route]
      if (!section) problems.push(`route "${route}" has no section mapping`)
      else if (!existsSync(resolve(PRODUCT, 'sections', section, 'spec.md'))) {
        problems.push(`route "${route}": missing product/sections/${section}/spec.md`)
      }
    }
    for (const section of NON_ROUTE_SECTIONS) {
      if (!existsSync(resolve(PRODUCT, 'sections', section, 'spec.md'))) problems.push(`missing product/sections/${section}/spec.md`)
    }
    expect(problems).toEqual([])
  })

  it('has no section directory without a route or the setup screens', () => {
    // Derived from the routes in App.tsx, so a removed route turns its section into a stray one.
    const known = new Set([...consoleRoutes().map((r) => ROUTE_SECTIONS[r]), ...NON_ROUTE_SECTIONS])
    const stray = sectionDirs().filter((d) => !known.has(d))
    expect(stray, `sections without a route: ${stray.join(', ')}`).toEqual([])
  })

  it('gives every section spec the required headings and existing type files', () => {
    const problems: string[] = []
    for (const section of sectionDirs()) {
      const file = `product/sections/${section}/spec.md`
      let text: string
      try {
        text = read(resolve(ROOT, file))
      } catch (e) {
        problems.push((e as Error).message)
        continue
      }
      for (const h of REQUIRED_HEADINGS) {
        if (!new RegExp(`^${h}\\s*$`, 'm').test(text)) problems.push(`${file}: missing heading "${h}"`)
      }
      const api = text.split(/^## API\s*$/m)[1]?.split(/^## /m)[0] ?? ''
      for (const p of new Set(api.match(/web\/console\/src\/types\/[a-z-]+\.ts/g) ?? [])) {
        if (!existsSync(resolve(ROOT, p))) problems.push(`section ${section}: named type file ${p} does not exist`)
      }
    }
    expect(problems).toEqual([])
  })

  it('contains no TypeScript files (design D4)', () => {
    const found: string[] = []
    const walk = (dir: string) => {
      for (const e of readdirSync(dir, { withFileTypes: true })) {
        const p = resolve(dir, e.name)
        if (e.isDirectory()) walk(p)
        else if (/\.tsx?$/.test(e.name)) found.push(p.replace(ROOT + '/', ''))
      }
    }
    if (existsSync(PRODUCT)) walk(PRODUCT)
    expect(found).toEqual([])
  })
})

describe('Design OS design tokens', () => {
  const css = read(resolve(__dirname, 'app.css'))
  const tailwind = read(resolve(__dirname, '../node_modules/tailwindcss/theme.css'))

  it('colors.json names palettes whose steps equal the app.css theme', () => {
    const colors = JSON.parse(read(resolve(PRODUCT, 'design-system/colors.json'))) as Record<string, string>
    const problems: string[] = []
    for (const role of ['primary', 'secondary']) {
      const palette = colors[role]
      const theme = cssVars(css, `color-${role}`)
      const base = cssVars(tailwind, `color-${palette}`)
      if (!palette || base.size === 0) {
        problems.push(`colors.json: "${role}" names no Tailwind palette (${palette})`)
        continue
      }
      expect(theme.size, `app.css has no --color-${role}-* tokens`).toBeGreaterThan(0)
      for (const [step, value] of theme) {
        const want = base.get(step)
        if (!want) problems.push(`--color-${role}-${step}: no step in Tailwind ${palette}`)
        else if (oklch(value).some((n, i) => Math.abs(n - (oklch(want)[i] as number)) > 0.0005)) {
          problems.push(`--color-${role}-${step}: differs from Tailwind ${palette}-${step}`)
        }
      }
    }
    if (cssVars(tailwind, `color-${colors.neutral}`).size === 0) problems.push(`colors.json: "neutral" names no Tailwind palette (${colors.neutral})`)
    expect(colors.neutral, 'colors.json "neutral" must be the grey family the components use most').toBe(consoleNeutral())
    expect(problems).toEqual([])
  })

  it('colors.json roles and status colours name existing Tailwind steps, light and dark alike', () => {
    type Roles = Record<string, string>
    const colors = JSON.parse(read(resolve(PRODUCT, 'design-system/colors.json'))) as {
      roles: { light: Roles; dark: Roles }
      status: Record<string, { light: Roles; dark: Roles }>
    }
    const entries: [string, string][] = []
    for (const mode of ['light', 'dark'] as const) {
      for (const [k, v] of Object.entries(colors.roles[mode])) entries.push([`roles.${mode}.${k}`, v])
      for (const [name, s] of Object.entries(colors.status)) {
        for (const [k, v] of Object.entries(s[mode])) entries.push([`status.${name}.${mode}.${k}`, v])
      }
    }
    expect(Object.keys(colors.roles.light).sort()).toEqual(Object.keys(colors.roles.dark).sort())
    const problems = entries.flatMap(([where, value]) => {
      const m = value.match(/^(?:(white)|([a-z]+)-(\d+))(?:\/(\d+))?$/)
      if (!m) return [`${where}: "${value}" is not <palette>-<step>[/<alpha>] or white`]
      if (m[1]) return []
      return cssVars(tailwind, `color-${m[2]}`).has(m[3] as string) ? [] : [`${where}: no Tailwind step ${m[2]}-${m[3]}`]
    })
    expect(problems).toEqual([])
  })

  it('typography.json first font families equal --font-sans and --font-mono', () => {
    const fonts = JSON.parse(read(resolve(PRODUCT, 'design-system/typography.json'))) as Record<string, string>
    const first = (name: string) => css.match(new RegExp(`--font-${name}:\\s*'?([^',;]+)`))?.[1]
    expect(fonts.heading).toBe(first('sans'))
    expect(fonts.body).toBe(first('sans'))
    expect(fonts.mono).toBe(first('mono'))
  })
})

// ---------------------------------------------------------------------------------------------------------------
// Console accessibility checks (change ui-a11y-tokens, design D2-D5, D8): contrast tables, code scan, app.css rules.
// ---------------------------------------------------------------------------------------------------------------

type Theme = 'light' | 'dark'
type Roles = Record<string, string>
interface Colors {
  roles: { light: Roles; dark: Roles }
  status: Record<string, { light: Roles; dark: Roles }>
}
type RGB = [number, number, number] // gamma-encoded sRGB, 0..1

const THEMES: Theme[] = ['light', 'dark']
const TAILWIND = () => read(resolve(__dirname, '../node_modules/tailwindcss/theme.css'))

function readColors(): Colors {
  return JSON.parse(read(resolve(PRODUCT, 'design-system/colors.json'))) as Colors
}

const encode = (x: number) => (x <= 0.0031308 ? 12.92 * x : 1.055 * Math.pow(x, 1 / 2.4) - 0.055)
const decode = (x: number) => (x <= 0.04045 ? x / 12.92 : Math.pow((x + 0.055) / 1.055, 2.4))
const clamp01 = (x: number) => Math.min(1, Math.max(0, x))

function oklchToRgb(value: string): RGB {
  const [l, c, h] = oklch(value) as [number, number, number]
  const a = c * Math.cos((h * Math.PI) / 180)
  const b = c * Math.sin((h * Math.PI) / 180)
  const l3 = Math.pow(l + 0.3963377774 * a + 0.2158037573 * b, 3)
  const m3 = Math.pow(l - 0.1055613458 * a - 0.0638541728 * b, 3)
  const s3 = Math.pow(l - 0.0894841775 * a - 1.291485548 * b, 3)
  const lin = [
    4.0767416621 * l3 - 3.3077115913 * m3 + 0.2309699292 * s3,
    -1.2684380046 * l3 + 2.6097574011 * m3 - 0.3413193965 * s3,
    -0.0041960863 * l3 - 0.7034186147 * m3 + 1.707614701 * s3,
  ]
  return lin.map((x) => encode(clamp01(x))) as RGB
}

/** `slate-500`, `white`, `black` or `slate-700/50` to an encoded colour and its alpha; undefined for an unknown name. */
function parseColour(spec: string): { rgb: RGB; alpha: number } | undefined {
  const m = spec.match(/^(?:(white|black)|([a-z]+)-(\d+))(?:\/(\d+))?$/)
  if (!m) return undefined
  const alpha = m[4] ? Number(m[4]) / 100 : 1
  if (m[1]) return { rgb: m[1] === 'white' ? [1, 1, 1] : [0, 0, 0], alpha }
  const value = cssVars(TAILWIND(), `color-${m[2]}`).get(m[3] as string)
  return value ? { rgb: oklchToRgb(value), alpha } : undefined
}

/** Colour over a backdrop (alpha compositing in encoded sRGB, as browsers do). */
function over(spec: string, backdrop: RGB): RGB {
  const c = parseColour(spec)
  if (!c) throw new Error(`unknown colour: ${spec}`)
  return c.rgb.map((v, i) => v * c.alpha + (backdrop[i] as number) * (1 - c.alpha)) as RGB
}

const luminance = (rgb: RGB) => 0.2126 * decode(rgb[0]) + 0.7152 * decode(rgb[1]) + 0.0722 * decode(rgb[2])
function ratioOf(a: RGB, b: RGB): number {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x) as [number, number]
  return (hi + 0.05) / (lo + 0.05)
}

/** A role of the theme that must exist (page, surface, ...). */
function mustRole(colors: Colors, theme: Theme, name: string): string {
  const v = colors.roles[theme][name]
  if (!v) throw new Error(`colors.json: no ${theme} role ${name}`)
  return v
}

/** Role name (`textMuted`, `success.text`) or raw colour to the colour spec it stands for. */
function roleSpec(colors: Colors, theme: Theme, name: string): string | undefined {
  const status = name.match(/^([a-z]+)\.([A-Za-z]+)$/)
  if (status) return colors.status[status[1] as string]?.[theme][status[2] as string]
  const role = colors.roles[theme][name]
  if (role) return role
  return /^[a-z]+$/.test(name) && name !== 'white' && name !== 'black' ? undefined : parseColour(name) ? name : undefined
}

interface Row { fg: string; bg: string; colours: string; ratio: number; min: number }

function parseTables(md: string): Record<Theme, Row[]> {
  const out: Record<Theme, Row[]> = { light: [], dark: [] }
  for (const theme of THEMES) {
    const heading = theme === 'light' ? '## Light theme' : '## Dark theme'
    const start = md.indexOf(`\n${heading}\n`)
    if (start < 0) continue
    const body = md.slice(start + heading.length + 2).split(/\n## /)[0] as string
    for (const line of body.split('\n')) {
      if (!line.startsWith('|')) continue
      const cells = line.split('|').slice(1, -1).map((c) => c.trim().replace(/`/g, ''))
      if (cells.length !== 5 || cells[0] === 'Foreground' || /^-+$/.test(cells[0] as string)) continue
      out[theme].push({ fg: cells[0] as string, bg: cells[1] as string, colours: cells[2] as string, ratio: Number(cells[3]), min: Number(cells[4]) })
    }
  }
  return out
}

const TEXT_ROLES = ['textStrong', 'text', 'textSecondary', 'textMuted', 'textFaint', 'link', 'placeholder']
const FILLS = ['action', 'actionHover', 'error.fill', 'error.fillHover', 'warning.fill', 'warning.fillHover']
/** Inverse surfaces (SaveBar, BenchmarkLog): raw steps, composited over the theme's page (design D2). */
const INVERSE_FILES = ['components/settings/SaveBar.tsx', 'components/model-dashboard/BenchmarkLog.tsx']

function requiredPairs(): [string, string, number][] {
  const out: [string, string, number][] = []
  for (const t of TEXT_ROLES) for (const b of ['page', 'surface']) out.push([t, b, 4.5])
  for (const t of ['textStrong', 'text', 'textSecondary']) for (const b of ['surfaceMuted', 'field']) out.push([t, b, 4.5])
  out.push(['placeholder', 'field', 4.5], ['activeText', 'activeSurface', 4.5])
  for (const f of FILLS) out.push(['onAction', f, 4.5])
  for (const s of ['success', 'error', 'warning']) for (const b of ['page', 'surface', `${s}.surface`]) out.push([`${s}.text`, b, 4.5])
  for (const t of ['focusRing', 'fieldBorder']) for (const b of ['page', 'surface', 'surfaceMuted', 'field']) out.push([t, b, 3])
  for (const t of ['toggleOn', 'toggleOff']) for (const b of ['page', 'surface']) out.push([t, b, 3])
  out.push(['onAction', 'toggleOn', 3], ['onAction', 'toggleOff', 3])
  out.push(['link', 'activeSurface', 3]) // active navigation icon: a graphic (WCAG 1.4.11)
  return out
}

/** Checks the pair tables of contrast.md against colors.json (design D2); returns one message per problem. */
function checkContrastTable(md: string, colors: Colors): string[] {
  const problems: string[] = []
  const tables = parseTables(md)
  for (const theme of THEMES) {
    const rows = tables[theme]
    if (rows.length === 0) problems.push(`contrast.md: no ${theme} table`)
    const surface = over(mustRole(colors, theme, 'surface'), [1, 1, 1])
    const page = over(mustRole(colors, theme, 'page'), [1, 1, 1])
    for (const row of rows) {
      const where = `${theme} ${row.fg} on ${row.bg}`
      const fg = roleSpec(colors, theme, row.fg)
      const bgParts = row.bg.split(' on ').map((b) => roleSpec(colors, theme, b)) // `amber-500/20 on slate-900`: a translucent fill on its parent
      const bg = bgParts.every(Boolean) ? bgParts.join(' on ') : undefined
      if (!fg || !bg) {
        problems.push(`${where}: unknown name`)
        continue
      }
      if (row.colours !== `${fg} on ${bg}`) problems.push(`${where}: Colours "${row.colours}" differs from tokens "${fg} on ${bg}"`)
      const bgRgb = (bgParts as string[]).reduceRight((under, c) => over(c, under), /^[A-Za-z.]+$/.test(row.bg) ? surface : page)
      const ratio = ratioOf(over(fg, bgRgb), bgRgb)
      if (Math.abs(ratio - row.ratio) > 0.0100001) problems.push(`${where}: states ${row.ratio}, computed ${ratio.toFixed(2)}`)
      if (ratio < row.min) problems.push(`${where}: ${ratio.toFixed(2)} below the minimum ${row.min}`)
    }
    for (const [fg, bg, min] of requiredPairs()) {
      const row = rows.find((r) => r.fg === fg && r.bg === bg)
      if (!row) problems.push(`${theme}: no row for ${fg} on ${bg}`)
      else if (row.min < min) problems.push(`${theme} ${fg} on ${bg}: minimum ${row.min} is below ${min}`)
    }
  }
  return problems
}

// ----- code scan (design D3) -----

const MIN_TEXT = 4.5
const MIN_UI = 3

interface Tok { text: string; variants: string[]; kind: 'text' | 'bg' | 'border'; colour: string }

function parseToken(raw: string): Tok | undefined {
  const m = raw.match(/^((?:[a-z0-9-]+:)*)(text|bg|border)-(white|black|[a-z]+-\d{2,3})(?:\/(\d+))?$/)
  if (!m) return undefined
  const colour = (m[3] as string) + (m[4] ? `/${m[4]}` : '')
  if (!parseColour(colour)) return undefined
  return { text: raw, variants: (m[1] as string).split(':').filter(Boolean), kind: m[2] as Tok['kind'], colour }
}

const tokens = (s: string): Tok[] => s.split(/\s+/).map(parseToken).filter((t): t is Tok => !!t)
const themeOf = (t: Tok): Theme => (t.variants.includes('dark') ? 'dark' : 'light')
const stateOf = (t: Tok) => t.variants.filter((v) => v !== 'dark').sort().join(':')

function attrOf(el: ts.JsxOpeningLikeElement, name: string): ts.JsxAttribute | undefined {
  return el.attributes.properties.find((p): p is ts.JsxAttribute => ts.isJsxAttribute(p) && p.name.getText() === name)
}
function attrText(el: ts.JsxOpeningLikeElement, name: string): string | undefined {
  const init = attrOf(el, name)?.initializer
  if (!init) return undefined
  if (ts.isStringLiteral(init)) return init.text
  if (ts.isJsxExpression(init) && init.expression) return ts.isStringLiteralLike(init.expression) ? init.expression.text : init.expression.getText()
  return undefined
}

interface Lit { text: string; node: ts.Node }

function literalsOf(root: ts.Node): Lit[] {
  const out: Lit[] = []
  const visit = (n: ts.Node) => {
    if (ts.isStringLiteralLike(n) || ts.isTemplateHead(n) || ts.isTemplateMiddle(n) || ts.isTemplateTail(n)) out.push({ text: n.text, node: n })
    ts.forEachChild(n, visit)
  }
  visit(root)
  return out
}

/** The JSX opening element whose attribute holds the node, if any. */
function ownerOf(n: ts.Node): ts.JsxOpeningLikeElement | undefined {
  for (let p = n.parent; p; p = p.parent) if (ts.isJsxAttribute(p)) return p.parent.parent as ts.JsxOpeningLikeElement
  return undefined
}

function allOpeningElements(root: ts.Node): ts.JsxOpeningLikeElement[] {
  const out: ts.JsxOpeningLikeElement[] = []
  const visit = (n: ts.Node) => {
    if (ts.isJsxOpeningElement(n) || ts.isJsxSelfClosingElement(n)) out.push(n)
    ts.forEachChild(n, visit)
  }
  visit(root)
  return out
}

function backgrounds(colors: Colors, theme: Theme, names: string[]): { name: string; rgb: RGB }[] {
  return names.map((name) => ({ name, rgb: over(roleSpec(colors, theme, name) as string, over(mustRole(colors, theme, 'surface'), [1, 1, 1])) }))
}

const MIN_TARGET = 24

/** Size in px of a spacing class value: `4` and `1.5` are 4 px units, `[5px]` is given in px. */
function spacingPx(v: string): number | undefined {
  const px = v.match(/^\[(\d+(?:\.\d+)?)px\]$/)
  if (px) return Number(px[1])
  return /^\d+(?:\.\d+)?$/.test(v) ? Number(v) * 4 : undefined
}

/** Classes without variants (`sm:`, `hover:`) that appear in any string of the className attribute, last one wins. */
function classSizes(el: ts.JsxOpeningLikeElement | undefined): Record<string, number> {
  const out: Record<string, number> = {}
  const cls = el && attrOf(el, 'className')
  if (!cls) return out
  for (const lit of literalsOf(cls)) {
    for (const raw of lit.text.split(/\s+/)) {
      const m = raw.match(/^(min-w|min-h|px|py|p|w|h|size)-(.+)$/)
      const v = m ? spacingPx(m[2] as string) : undefined
      if (m && v !== undefined) out[m[1] as string] = v
    }
  }
  return out
}

const unwrap = (n: ts.Expression): ts.Expression => (ts.isParenthesizedExpression(n) ? unwrap(n.expression) : n)

/** Every class word of the className attribute, from all its string literals. */
function classWords(el: ts.JsxOpeningLikeElement): string[] {
  const cls = attrOf(el, 'className')
  return cls ? literalsOf(cls).flatMap((l) => l.text.split(/\s+/)).filter(Boolean) : []
}

/** Icons shown by a child expression: capitalised self-closing elements, in a condition or `&&` too; undefined when anything else is shown. An element hidden by an unprefixed `hidden` class shows nothing (design D12 R3). */
function iconsOf(n: ts.Node): ts.JsxSelfClosingElement[] | undefined {
  if (ts.isJsxText(n)) return n.containsOnlyTriviaWhiteSpaces ? [] : undefined
  if (ts.isJsxSelfClosingElement(n)) return /^[A-Z]/.test(n.tagName.getText()) ? [n] : undefined
  if (ts.isJsxElement(n) && /^[a-z]/.test(n.openingElement.tagName.getText()) && classWords(n.openingElement).includes('hidden')) return []
  if (ts.isJsxExpression(n)) return n.expression ? iconsOf(n.expression) : []
  if (!ts.isExpression(n)) return undefined
  const e = unwrap(n)
  if (e.kind === ts.SyntaxKind.NullKeyword) return []
  if (ts.isConditionalExpression(e)) {
    const [a, b] = [iconsOf(e.whenTrue), iconsOf(e.whenFalse)]
    return a && b ? [...a, ...b] : undefined
  }
  if (ts.isBinaryExpression(e) && e.operatorToken.kind === ts.SyntaxKind.AmpersandAmpersandToken) return iconsOf(e.right)
  return ts.isJsxSelfClosingElement(e) ? iconsOf(e) : undefined
}

/** Name and size problems of one icon-only `button`, and the name problem of an icon-only `th` (design D9, D12 R3); other elements and switches (own rule) give none. */
function iconButtonProblems(el: ts.JsxOpeningLikeElement, at: (n: ts.Node) => string): string[] {
  const tag = el.tagName.getText()
  if ((tag !== 'button' && tag !== 'th') || attrText(el, 'role') === 'switch' || !ts.isJsxElement(el.parent)) return []
  const parts = el.parent.children.map(iconsOf)
  if (parts.some((p) => !p)) return []
  const icons = parts.flatMap((p) => p as ts.JsxSelfClosingElement[])
  if (icons.length === 0) return []
  const problems: string[] = []
  if (!attrOf(el, 'aria-label') && !attrOf(el, 'aria-labelledby')) problems.push(`${at(el)}: icon-only ${tag} has no accessible name (aria-label, aria-labelledby or sr-only text; a title does not count)`)
  if (tag === 'th') return problems
  const c = classSizes(el)
  const iconSize = (axis: 'w' | 'h') => Math.max(...icons.map((i) => { const z = classSizes(i); return z[axis] ?? z.size ?? 24 }))
  const dim = (axis: 'w' | 'h') => {
    const own = c[axis] ?? c.size
    const pad = c[axis === 'w' ? 'px' : 'py'] ?? c.p ?? 0
    return Math.max(own ?? iconSize(axis) + 2 * pad, c[axis === 'w' ? 'min-w' : 'min-h'] ?? 0)
  }
  const [w, h] = [dim('w'), dim('h')]
  if (w < MIN_TARGET || h < MIN_TARGET) problems.push(`${at(el)}: icon-only button measures ${w} by ${h} px, below ${MIN_TARGET} by ${MIN_TARGET}`)
  return problems
}

/** Height in px of the hit area of a switch: its `h-` class plus an invisible `before:-inset-y-[Npx]` on both sides. */
function switchHitHeight(el: ts.JsxOpeningLikeElement): number {
  const cls = attrOf(el, 'className')
  const text = cls ? literalsOf(cls).map((l) => l.text).join(' ') : ''
  const extra = Number(text.match(/(?:^|\s)before:-inset-y-\[(\d+(?:\.\d+)?)px\]/)?.[1] ?? 0)
  return (classSizes(el).h ?? 0) + 2 * extra
}

// ----- control rules (change ui-a11y-controls, design D12 R1, R2, R4-R7) -----

const FIELD_TAGS = ['input', 'select', 'textarea']
const CLICK_TAGS = ['button', 'a', 'input', 'select', 'textarea', 'label', 'summary']
/** 320 CSS px less 2 rem. */
const MAX_FIXED_WIDTH = 288

const tagOf = (el: ts.JsxOpeningLikeElement) => el.tagName.getText()
const isField = (el: ts.JsxOpeningLikeElement) => FIELD_TAGS.includes(tagOf(el)) && !(tagOf(el) === 'input' && attrText(el, 'type') === 'hidden')

/** Opening elements of the JSX elements around an element, innermost first. */
function ancestorsOf(el: ts.JsxOpeningLikeElement): ts.JsxOpeningLikeElement[] {
  const out: ts.JsxOpeningLikeElement[] = []
  for (let n: ts.Node | undefined = (ts.isJsxOpeningElement(el) ? el.parent : el).parent; n; n = n.parent) if (ts.isJsxElement(n)) out.push(n.openingElement)
  return out
}

/** Opening elements inside an element, the element itself excluded. */
const descendantsOf = (el: ts.JsxOpeningLikeElement) => (ts.isJsxOpeningElement(el) ? allOpeningElements(el.parent).filter((d) => d !== el) : [])

/** The call an onClick handler makes: `open(m)` for `() => open(m)`, `onExpand` for `onExpand`. */
function handlerCall(el: ts.JsxOpeningLikeElement): string {
  const init = attrOf(el, 'onClick')?.initializer
  const e = init && ts.isJsxExpression(init) && init.expression ? unwrap(init.expression) : undefined
  if (!e) return ''
  if (!ts.isArrowFunction(e) && !ts.isFunctionExpression(e)) return e.getText()
  const body = e.body
  if (!ts.isBlock(body)) return unwrap(body).getText()
  return body.statements.length === 1 && ts.isExpressionStatement(body.statements[0]!) ? body.statements[0]!.expression.getText() : body.getText()
}

/** Width in px of a `w-`, `min-w-` or `size-` value: spacing units, `[Npx]` or `[Nrem]`. */
function widthPx(v: string): number | undefined {
  const rem = v.match(/^\[(\d+(?:\.\d+)?)rem\]$/)
  return rem ? Number(rem[1]) * 16 : spacingPx(v)
}

function controlProblems(sf: ts.SourceFile, at: (n: ts.Node) => string): string[] {
  const problems: string[] = []
  const els = allOpeningElements(sf)
  const labels = els.filter((el) => tagOf(el) === 'label')
  const htmlFors = new Set(labels.map((l) => attrText(l, 'htmlFor')).filter(Boolean))
  const fieldIds = new Set(els.filter(isField).map((el) => attrText(el, 'id')).filter(Boolean))
  const labelledBy = els.map((el) => attrText(el, 'aria-labelledby')).filter((t): t is string => !!t)
  for (const el of els) {
    const tag = tagOf(el)
    const words = classWords(el)
    const ancestors = ancestorsOf(el)
    // R1: a form control needs a programmatic label
    if (isField(el)) {
      const id = attrText(el, 'id')
      const named = attrOf(el, 'aria-label') || attrOf(el, 'aria-labelledby') || ancestors.some((a) => tagOf(a) === 'label') || (id && htmlFors.has(id))
      if (!named) problems.push(`${at(el)}: ${tag} has no label (a tied label, aria-label or aria-labelledby; placeholder and title do not count)`)
    }
    // R2: a label names a control
    if (tag === 'label') {
      const htmlFor = attrText(el, 'htmlFor')
      const id = attrText(el, 'id')
      const tied = (htmlFor && fieldIds.has(htmlFor)) || descendantsOf(el).some(isField) || (id && labelledBy.some((t) => t.includes(id)))
      if (!tied) problems.push(`${at(el)}: label is tied to no control (htmlFor, a wrapped control or an id referenced by aria-labelledby)`)
    }
    // R4: a click-only element offers its action through a button
    if (/^[a-z]/.test(tag) && !CLICK_TAGS.includes(tag) && attrOf(el, 'onClick')) {
      const call = handlerCall(el)
      const parent = ancestors[0]
      const sameAction = (b: ts.JsxOpeningLikeElement) => tagOf(b) === 'button' && call !== '' && (attrText(b, 'onClick') ?? '').includes(call)
      // inside the element a handler-free button is the keyboard path; a sibling must run the same action
      const paired = descendantsOf(el).some((b) => tagOf(b) === 'button' && (!attrOf(b, 'onClick') || sameAction(b))) || (parent ? descendantsOf(parent) : []).some(sameAction)
      if (!/^\w+\.stopPropagation\(\)$/.test(call) && !words.includes('inset-0') && !paired) problems.push(`${at(el)}: ${tag} reacts to a click but offers no button for the same action`)
    }
    // R5: no reduced opacity on elements with text; hover-revealed controls appear on focus
    if (/^[a-z]/.test(tag)) {
      const dim = words.find((w) => /^opacity-(\d+)$/.test(w) && Number(w.slice(8)) > 0 && Number(w.slice(8)) < 100)
      if (dim) problems.push(`${at(el)}: ${dim} draws text below full opacity`)
      const hoverOnly = words.includes('opacity-0') && words.includes('group-hover:opacity-100') && !words.some((w) => w === 'focus-within:opacity-100' || w === 'group-focus-within:opacity-100')
      if (hoverOnly && descendantsOf(el).some((d) => ['button', 'a', ...FIELD_TAGS].includes(tagOf(d)))) problems.push(`${at(el)}: controls revealed on hover stay invisible on focus (add focus-within:opacity-100)`)
    }
    // R6: a table scrolls inside its own container
    if (tag === 'table' && !ancestors.some((a) => classWords(a).some((w) => w === 'overflow-x-auto' || w === 'overflow-auto'))) problems.push(`${at(el)}: table has no overflow-x-auto container`)
    // R7: fixed widths fit a 320 px viewport
    // a cap shrinks w- and size- only; min-w- beats max-w- in CSS
    const capped = words.some((w) => {
      const v = w.match(/^max-w-(.+)$/)?.[1]
      return v !== undefined && (/^\[calc\(100vw-[\d.]+rem\)\]$/.test(v) || v === 'full' || (widthPx(v) ?? Infinity) <= MAX_FIXED_WIDTH)
    })
    for (const w of words) {
      const m = w.match(/^(w|min-w|size)-(.+)$/)
      const px = m ? widthPx(m[2] as string) : undefined
      if (px !== undefined && px > MAX_FIXED_WIDTH && (m?.[1] === 'min-w' || !capped)) problems.push(`${at(el)}: ${w} is wider than ${MAX_FIXED_WIDTH} px without a max-w- cap that fits`)
    }
  }
  return problems
}

/** `opts.inverse`: a file whose surfaces are dark in both themes; each text colour is checked against the backgrounds of its own element and its ancestors, and the pairs are collected in `opts.pairs` as `theme|fg|bg`. */
function scanSource(file: string, source: string, colors: Colors, opts: { inverse?: boolean; pairs?: Set<string> } = {}): string[] {
  const sf = ts.createSourceFile(file, source, ts.ScriptTarget.Latest, true, ts.ScriptKind.TSX)
  const problems: string[] = []
  const at = (n: ts.Node) => `${file}:${sf.getLineAndCharacterOfPosition(n.getStart()).line + 1}`
  const surface = (t: Theme) => over(mustRole(colors, t, 'surface'), [1, 1, 1])
  const ref = (t: Theme) => over(mustRole(colors, t, t === 'light' ? 'page' : 'surface'), surface(t))
  const pick = (map: Map<string, Tok>, t: Theme, s: string) =>
    map.get(`${t}|${s}`) ?? map.get(`${t}|`) ?? (t === 'dark' ? (map.get(`light|${s}`) ?? map.get('light|')) : undefined)

  const check = (cls: string, node: ts.Node) => {
    const text = new Map<string, Tok>()
    const bg = new Map<string, Tok>()
    const states = new Set<string>([''])
    for (const t of tokens(cls)) {
      if (t.variants.includes('disabled') || t.kind === 'border') continue
      ;(t.kind === 'text' ? text : bg).set(`${themeOf(t)}|${stateOf(t)}`, t)
      states.add(stateOf(t))
    }
    for (const theme of THEMES) {
      for (const state of states) {
        const fgTok = pick(text, theme, state)
        if (!fgTok) continue
        const bgTok = pick(bg, theme, state)
        if (!bgTok && /^(white|black)$/.test(fgTok.colour)) continue // sits on a filled parent
        const bgRgb = bgTok ? over(bgTok.colour, surface(theme)) : ref(theme)
        const ratio = ratioOf(over(fgTok.colour, bgRgb), bgRgb)
        if (ratio < MIN_TEXT) {
          problems.push(`${at(node)}: ${fgTok.text} on ${bgTok ? bgTok.text : 'the ' + theme + ' reference background'} (${theme}${state ? ' ' + state : ''}) ${ratio.toFixed(2)} < ${MIN_TEXT}`)
        }
      }
    }
  }

  const bgMapOf = (el: ts.JsxOpeningLikeElement) => {
    const map = new Map<string, Tok>()
    const cls = attrOf(el, 'className')
    for (const lit of cls ? literalsOf(cls) : []) for (const t of tokens(lit.text)) if (t.kind === 'bg' && !t.variants.includes('disabled')) map.set(`${themeOf(t)}|${stateOf(t)}`, t)
    return map
  }
  const page = (t: Theme) => over(mustRole(colors, t, 'page'), [1, 1, 1])
  const checkInverse = (lit: Lit, owner: ts.JsxOpeningLikeElement) => {
    const text = new Map<string, Tok>()
    const states = new Set<string>([''])
    for (const t of tokens(lit.text)) {
      if (t.variants.includes('disabled') || t.kind !== 'text') continue
      text.set(`${themeOf(t)}|${stateOf(t)}`, t)
      states.add(stateOf(t))
    }
    if (text.size === 0) return
    const chain: ts.JsxOpeningLikeElement[] = [owner]
    for (let n: ts.Node = owner; n.parent; n = n.parent) if (ts.isJsxElement(n.parent) && !chain.includes(n.parent.openingElement)) chain.push(n.parent.openingElement)
    const maps = chain.map(bgMapOf) // innermost first
    for (const key of maps[0]!.keys()) states.add(key.split('|')[1] as string)
    for (const theme of THEMES) {
      for (const state of states) {
        const fgTok = pick(text, theme, state)
        if (!fgTok) continue
        let names: string[] = [] // innermost first; an opaque fill hides everything below it
        for (const m of [...maps].reverse()) {
          const b = pick(m, theme, state)
          if (b) names = parseColour(b.colour)!.alpha < 1 ? [b.colour, ...names] : [b.colour]
        }
        if (names.length === 0) {
          problems.push(`${at(lit.node)}: ${fgTok.text} (${theme}) has no background class on its element or an ancestor`)
          continue
        }
        const bgRgb = names.reduceRight((under, c) => over(c, under), page(theme))
        const ratio = ratioOf(over(fgTok.colour, bgRgb), bgRgb)
        opts.pairs?.add(`${theme}|${fgTok.colour}|${names.join(' on ')}`)
        if (ratio < MIN_TEXT) problems.push(`${at(lit.node)}: ${fgTok.text} on ${names.join(' on ')} (${theme}${state ? ' ' + state : ''}) ${ratio.toFixed(2)} < ${MIN_TEXT}`)
      }
    }
  }

  // outline-none and legacy placeholder utilities: any class string; text colours: per class string
  for (const lit of literalsOf(sf)) {
    const words = lit.text.split(/\s+/)
    if (words.some((t) => /(^|:)outline-none$/.test(t))) problems.push(`${at(lit.node)}: outline-none suppresses the focus outline`)
    if (words.some((t) => /(^|:)placeholder-[a-z]+(-\d+)?(\/\d+)?$/.test(t))) problems.push(`${at(lit.node)}: legacy placeholder-* utility overrides the placeholder role (use ::placeholder or placeholder:text-*)`)
    const owner = ownerOf(lit.node)
    if (owner && attrText(owner, 'aria-hidden') === 'true') continue
    if (opts.inverse) {
      if (owner) checkInverse(lit, owner)
      continue
    }
    check(lit.text, lit.node)
  }

  // object maps such as { bg: '...', text: '...' } are class strings split over two literals
  const visitObjects = (n: ts.Node) => {
    if (ts.isObjectLiteralExpression(n)) {
      const val = (key: string) => n.properties.flatMap((p) => (ts.isPropertyAssignment(p) && p.name.getText() === key && ts.isStringLiteralLike(p.initializer) ? [p.initializer.text] : []))
      const [bg, text, accent] = [val('bg'), val('text'), val('accent')]
      if (bg.length && (text.length || accent.length)) check([...bg, ...text, ...accent].join(' '), n)
    }
    ts.forEachChild(n, visitObjects)
  }
  if (!opts.inverse) visitObjects(sf)

  for (const el of allOpeningElements(sf)) {
    const tag = el.tagName.getText()
    const cls = attrOf(el, 'className')
    const lits = cls ? literalsOf(cls) : []
    const type = attrText(el, 'type')
    const isField = tag === 'select' || tag === 'textarea' || (tag === 'input' && !['checkbox', 'radio', 'range'].includes(type ?? ''))
    if (isField) {
      for (const lit of lits) {
        const border = new Map<string, Tok>()
        for (const t of tokens(lit.text)) if (t.kind === 'border' && stateOf(t) === '') border.set(themeOf(t), t)
        if (border.size === 0) continue
        for (const theme of THEMES) {
          const tok = border.get(theme) ?? (theme === 'dark' ? border.get('light') : undefined)
          if (!tok) continue
          for (const b of backgrounds(colors, theme, ['page', 'surface', 'surfaceMuted'])) {
            const ratio = ratioOf(over(tok.colour, b.rgb), b.rgb)
            if (ratio < MIN_UI) problems.push(`${at(lit.node)}: field border ${tok.text} on ${b.name} (${theme}) ${ratio.toFixed(2)} < ${MIN_UI}`)
          }
        }
      }
    }
    problems.push(...iconButtonProblems(el, at))
    if (attrText(el, 'role') === 'switch') {
      const missing = [attrOf(el, 'aria-checked') ? '' : 'aria-checked', attrOf(el, 'aria-label') || attrOf(el, 'aria-labelledby') ? '' : 'accessible name'].filter(Boolean)
      if (missing.length) problems.push(`${at(el)}: switch is missing ${missing.join(' and ')}`)
      // A switch that shows its state as text ("Enabled") has no track and knob; its fill is a surface for that text.
      const showsText = ts.isJsxElement(el.parent) && el.parent.children.some((c) => iconsOf(c) === undefined)
      for (const lit of showsText ? [] : lits) {
        const toks = tokens(lit.text).filter((t) => t.kind === 'bg')
        for (const t of toks) {
          const own = themeOf(t)
          const hasDark = toks.some((o) => themeOf(o) === 'dark' && stateOf(o) === stateOf(t))
          for (const theme of THEMES) {
            if (theme !== own && !(theme === 'dark' && own === 'light' && !hasDark)) continue
            for (const b of backgrounds(colors, theme, ['page', 'surface'])) {
              const track = over(t.colour, b.rgb)
              for (const [what, fg] of [['track', track], ['knob', [1, 1, 1] as RGB]] as [string, RGB][]) {
                const ratio = what === 'track' ? ratioOf(track, b.rgb) : ratioOf(fg, track)
                if (ratio < MIN_UI) problems.push(`${at(lit.node)}: switch ${what} ${t.text} ${what === 'track' ? 'on ' + b.name : 'under the white knob'} (${theme}) ${ratio.toFixed(2)} < ${MIN_UI}`)
              }
            }
          }
        }
      }
    }
  }
  problems.push(...controlProblems(sf, at))
  return [...new Set(problems)]
}

function consoleSources(): { file: string; text: string }[] {
  const out: { file: string; text: string }[] = []
  const walk = (dir: string) => {
    for (const e of readdirSync(dir, { withFileTypes: true })) {
      const p = resolve(dir, e.name)
      if (e.isDirectory()) walk(p)
      else if (/\.tsx$/.test(e.name) && !/\.test\.tsx$/.test(e.name)) out.push({ file: p.slice(__dirname.length + 1), text: readFileSync(p, 'utf8') })
    }
  }
  walk(__dirname)
  return out
}

describe('Design OS contrast table', () => {
  const colors = readColors()
  const md = () => read(resolve(PRODUCT, 'design-system/contrast.md'))

  it('lists the required pairs, matches colors.json and reaches every minimum', () => {
    expect(checkContrastTable(md(), colors)).toEqual([])
  })

  it('names role, background, ratio and minimum for a failing role', () => {
    const bad = structuredClone(colors)
    bad.roles.light.textFaint = 'slate-400'
    const problems = checkContrastTable(md(), bad)
    expect(problems).toContain('light textFaint on page: 2.51 below the minimum 4.5')
  })

  it('fails a muted role listed on a muted surface', () => {
    const extra = md().replace('## Dark theme', '| textMuted | surfaceMuted | slate-500 on slate-100 | 4.35 | 4.5 |\n\n## Dark theme')
    expect(checkContrastTable(extra, colors)).toContain('light textMuted on surfaceMuted: 4.35 below the minimum 4.5')
  })

  it('fails on a drifted ratio or a missing row', () => {
    const drift = md().replace(/(\| `textMuted` \| `page` \| [^|]+\| )[\d.]+/, '$19.99')
    expect(checkContrastTable(drift, colors).some((p) => p.startsWith('light textMuted on page: states 9.99'))).toBe(true)
    const missing = md().split('\n').filter((l) => !/^\| `onAction` \| `toggleOff` /.test(l)).join('\n')
    expect(checkContrastTable(missing, colors)).toContain('light: no row for onAction on toggleOff')
  })

  it('requires the link icon on activeSurface in both themes at 3:1', () => {
    const missing = md().split('\n').filter((l) => !/^\| `link` \| `activeSurface` /.test(l)).join('\n')
    const problems = checkContrastTable(missing, colors)
    expect(problems).toContain('light: no row for link on activeSurface')
    expect(problems).toContain('dark: no row for link on activeSurface')
    const lowered = md().replace(/(\| `link` \| `activeSurface` \| [^|]+\| [\d.]+ \| )3 \|/g, '$12 |')
    expect(checkContrastTable(lowered, colors)).toEqual(['light link on activeSurface: minimum 2 is below 3', 'dark link on activeSurface: minimum 2 is below 3'])
  })

  it('lists every foreground/background pair of the inverse surfaces', () => {
    const rows = parseTables(md())
    const problems: string[] = []
    for (const file of INVERSE_FILES) {
      const pairs = new Set<string>()
      scanSource(file, consoleSources().find((c) => c.file === file)?.text ?? '', colors, { inverse: true, pairs })
      for (const pair of pairs) {
        const [theme, fg, bg] = pair.split('|') as [Theme, string, string]
        if (!rows[theme].some((r) => r.fg === fg && r.bg === bg && r.min >= MIN_TEXT)) problems.push(`${file}: no ${theme} row for ${fg} on ${bg} in contrast.md`)
      }
    }
    expect(problems).toEqual([])
  })
})

describe('Design OS console scan', () => {
  const colors = readColors()
  const scan = (src: string) => scanSource('Fixture.tsx', src, colors)

  it('passes the console source', () => {
    const problems = consoleSources().flatMap((s) => scanSource(s.file, s.text, colors, { inverse: INVERSE_FILES.includes(s.file) }))
    expect(problems).toEqual([])
  })

  it('checks inverse surfaces as concrete pairs, hover included', () => {
    const inv = (src: string) => scanSource('Fixture.tsx', src, colors, { inverse: true })
    expect(inv('const a = <div data-inverse className="bg-slate-900"><p className="text-slate-300">x</p></div>')).toEqual([])
    expect(inv('const a = <div data-inverse className="bg-white"><p className="text-slate-300">x</p></div>').join()).toContain('slate-300 on white (light)')
    expect(inv('const a = <div className="bg-slate-900"><button className="text-slate-300 hover:text-slate-900 hover:bg-slate-700">x</button></div>').join()).toContain('(light hover)')
    expect(inv('const a = <p className="text-slate-300">x</p>').join()).toContain('no background class')
  })

  it('checks bg and text of an object map together', () => {
    expect(scan("const a = { bg: 'bg-slate-100 dark:bg-slate-700', text: 'text-slate-600 dark:text-slate-400' }").join()).toContain('3.94')
    expect(scan("const a = { bg: 'bg-slate-100 dark:bg-slate-700', text: 'text-slate-600 dark:text-slate-300' }")).toEqual([])
  })

  it('fails a legacy placeholder utility', () => {
    expect(scan('const a = <input className="placeholder-slate-400 dark:placeholder-slate-300" />').join()).toContain('legacy placeholder-*')
    expect(scan('const a = <input aria-label="x" className="placeholder:text-slate-500 dark:placeholder:text-slate-300" />')).toEqual([])
  })

  it('fails faint meaningful text and passes decorative icons', () => {
    expect(scan('const a = <span className="text-slate-300 italic">Not set</span>').join()).toContain('text-slate-300')
    expect(scan('const a = <span className="font-mono text-slate-500 dark:text-slate-600">KEY</span>').join()).toContain('dark:text-slate-600 on the dark reference background (dark)')
    expect(scan('const a = <X aria-hidden="true" className="text-slate-300" />')).toEqual([])
  })

  it('checks the background of the same class string', () => {
    expect(scan('const a = <b className="bg-slate-100 text-slate-500" />').join()).toContain('4.35')
    expect(scan('const a = <b className="dark:bg-slate-700 dark:text-slate-400" />').join()).toContain('3.94')
    expect(scan('const a = <b className="bg-red-500 text-white" />').join()).toContain('3.82')
    expect(scan('const a = <b className="bg-amber-600 text-white" />').join()).toContain('3.19')
    expect(scan('const a = <b className="bg-amber-700 dark:bg-amber-500 text-white" />').join()).toContain('2.15')
    expect(scan('const a = <b className="bg-amber-700 dark:bg-amber-700 text-white" />')).toEqual([])
  })

  it('fails a light text class without a dark override', () => {
    expect(scan('const a = <b className="text-slate-500" />').join()).toContain('3.07')
    expect(scan('const a = <b className="text-slate-500 dark:text-slate-400" />')).toEqual([])
  })

  it('fails a faint field border and skips checkboxes', () => {
    expect(scan('const a = <input className="border border-slate-200" />').join()).toContain('1.23')
    expect(scan('const a = <input type="checkbox" aria-label="x" className="border border-slate-200" />')).toEqual([])
    expect(scan('const a = <select aria-label="x" className="border-slate-500 dark:border-slate-400" />')).toEqual([])
  })

  it('checks switch tracks, state and name', () => {
    const faint = scan('const a = <button role="switch" aria-checked="false" aria-label="x" className="bg-slate-200 dark:bg-slate-600" />')
    expect(faint.some((p) => p.includes('(light)'))).toBe(true)
    expect(faint.some((p) => p.includes('(dark)'))).toBe(true)
    expect(scan('const a = <button role="switch" className="bg-slate-500" />').join()).toContain('missing aria-checked and accessible name')
    expect(scan('const a = <button role="switch" aria-checked="true" aria-label="x" className="bg-indigo-500 dark:bg-indigo-400" />')).toEqual([])
    // State shown as text: no track to measure.
    expect(scan('const a = <button role="switch" aria-checked={on} aria-labelledby={l} className="bg-emerald-50 text-emerald-700">{on ? \'Enabled\' : \'Disabled\'}</button>')).toEqual([])
  })

  it('names and sizes icon-only buttons', () => {
    const unnamed = [
      '<button className="p-1"><X className="w-4 h-4" /></button>',
      '<button title="Close" className="p-1"><X className="w-4 h-4" /></button>',
      '<button className="p-1">{open ? <ChevronUp className="w-4 h-4" /> : <ChevronDown className="w-4 h-4" />}</button>',
    ]
    for (const f of unnamed) expect(scan(`const a = ${f}`).join(), f).toContain('no accessible name')
    expect(scan('const a = <button aria-label="Close" className="p-1"><X className="w-4 h-4" /></button>')).toEqual([])
    expect(scan('const a = <button aria-labelledby="t" className="p-1"><X className="w-4 h-4" /></button>')).toEqual([])
    // Content other than icons is a name of its own.
    expect(scan('const a = <button className="p-1"><X className="w-4 h-4" /> Close</button>')).toEqual([])
    expect(scan('const a = <button className="p-1">{open ? <X className="w-4 h-4" /> : label}</button>')).toEqual([])
  })

  it('measures icon-only buttons against 24 px', () => {
    const small = [
      '<button aria-label="x" className="p-0.5"><Minus className="w-3 h-3" /></button>',
      '<button aria-label="x"><Eye className="w-4 h-4" /></button>',
      '<button aria-label="x" className="w-4 h-4 p-1"><X className="w-4 h-4" /></button>',
    ]
    for (const f of small) expect(scan(`const a = ${f}`).join(), f).toContain('measures 16 by 16 px')
    const ok = [
      '<button aria-label="x" className="p-1"><X className="w-4 h-4" /></button>',
      '<button aria-label="x" className="p-[5px]"><X className="w-3.5 h-3.5" /></button>',
      '<button aria-label="x" className="w-6 h-6"><X className="w-4 h-4" /></button>',
      '<button aria-label="x" className="min-w-6 min-h-6"><X className="w-4 h-4" /></button>',
      '<button aria-label="x" className="p-1 sm:p-0 hover:p-0"><X className="size-4" /></button>',
    ]
    for (const f of ok) expect(scan(`const a = ${f}`), f).toEqual([])
    // A switch is measured by its hit area instead.
    expect(scan('const a = <button role="switch" aria-checked="true" aria-label="x" className="bg-indigo-500 dark:bg-indigo-400 w-6 h-3.5" />')).toEqual([])
  })

  it('extends the hit area of the model configuration switch to 24 px', () => {
    const file = 'components/provider-management/ModelConfigTable.tsx'
    const sf = ts.createSourceFile(file, read(resolve(__dirname, file)), ts.ScriptTarget.Latest, true, ts.ScriptKind.TSX)
    const toggle = allOpeningElements(sf).find((el) => attrText(el, 'role') === 'switch' && (attrText(el, 'aria-label') ?? '').includes('Enable'))
    expect(toggle, 'no switch named "Enable {config name}"').toBeDefined()
    expect(switchHitHeight(toggle as ts.JsxOpeningLikeElement)).toBeGreaterThanOrEqual(MIN_TARGET)
    const fixture = ts.createSourceFile('F.tsx', 'const a = <button role="switch" className="w-6 h-3.5" />', ts.ScriptTarget.Latest, true, ts.ScriptKind.TSX)
    expect(switchHitHeight(allOpeningElements(fixture)[0] as ts.JsxOpeningLikeElement)).toBe(14)
  })

  it('fails outline-none in any variant', () => {
    expect(scan('const a = <b className="focus:outline-none" />').join()).toContain('outline-none')
  })

  it('fails unlabelled controls and labels without a control', () => {
    const unlabelled = ['<input placeholder="Search" />', '<input type="checkbox" />', '<select title="Role"><option>a</option></select>']
    for (const f of unlabelled) expect(scan(`const a = ${f}`).join(), f).toContain('has no label')
    const sibling = scan('const a = <><label>Name</label><input /></>').join()
    expect(sibling).toContain('input has no label')
    expect(sibling).toContain('label is tied to no control')
    const ok = [
      '<><label htmlFor={id}>Name</label><input id={id} /></>',
      '<label>Name <input /></label>',
      '<input aria-label="Search models" />',
      '<textarea aria-labelledby={h} />',
      '<input type="hidden" />',
      '<><label id={l}>Enabled</label><button role="switch" aria-checked="true" aria-labelledby={l} /></>',
    ]
    for (const f of ok) expect(scan(`const a = ${f}`), f).toEqual([])
  })

  it('fails a click-only element without a button', () => {
    const bad = ['<div><button>Other</button><div onClick={open}>Name</div></div>', '<tr onClick={() => open(m)}><td>{m.name}</td></tr>', '<tr onClick={() => open(m)}><td><button onClick={() => toggle(m)}>On</button></td></tr>']
    for (const f of bad) expect(scan(`const a = ${f}`).join(), f).toContain('offers no button')
    const ok = [
      '<tr onClick={() => open(m)}><td><button aria-expanded={x}>{m.name}</button></td></tr>',
      '<div><button aria-label="Details" onClick={onExpand}><X /></button><div onClick={onExpand}>Name</div></div>',
      '<div className="fixed inset-0" onClick={onClose} />',
      '<td onClick={(e) => e.stopPropagation()}>x</td>',
    ]
    for (const f of ok) expect(scan(`const a = ${f}`), f).toEqual([])
  })

  it('names icon-only headers and buttons whose text is hidden', () => {
    expect(scan('const a = <th><Brain className="w-4 h-4" /></th>').join()).toContain('icon-only th has no accessible name')
    expect(scan('const a = <button className="p-2"><Plus className="w-4 h-4" /><span className="hidden sm:inline">Add User</span></button>').join()).toContain('icon-only button has no accessible name')
    expect(scan('const a = <th><Brain aria-hidden="true" /><span className="sr-only">Reasoning</span></th>')).toEqual([])
    expect(scan('const a = <button aria-label="Add User" className="p-2"><Plus className="w-4 h-4" /><span className="hidden sm:inline">Add User</span></button>')).toEqual([])
  })

  it('fails reduced opacity and hover-only controls', () => {
    expect(scan('const a = <div className="opacity-75"><p>LDAP</p></div>').join()).toContain('opacity-75')
    expect(scan('const a = <div className="opacity-0 group-hover:opacity-100"><button aria-label="Delete">x</button></div>').join()).toContain('invisible on focus')
    const ok = [
      '<button className="disabled:opacity-50">Save</button>',
      '<Maximize2 className="opacity-50" />',
      '<div className="opacity-0 group-hover:opacity-100 focus-within:opacity-100"><button aria-label="Delete">x</button></div>',
    ]
    for (const f of ok) expect(scan(`const a = ${f}`), f).toEqual([])
  })

  it('fails tables without a scroll container and fixed widths above 288 px', () => {
    expect(scan('const a = <div><table /></div>').join()).toContain('no overflow-x-auto container')
    expect(scan('const a = <div className="fixed w-80">x</div>').join()).toContain('w-80 is wider than 288 px')
    for (const f of ['w-80 max-w-[400px]', 'min-w-[400px] max-w-[calc(100vw-2rem)]', 'w-80 max-w-md']) expect(scan(`const a = <div className="${f}">x</div>`).join(), f).toContain('is wider than 288 px')
    expect(scan('const a = <div className="min-w-[400px]">x</div>').join()).toContain('min-w-[400px] is wider than 288 px')
    const ok = [
      '<div className="overflow-x-auto"><table /></div>',
      '<div className="fixed w-80 max-w-[calc(100vw-2rem)]">x</div>',
      '<div className="md:w-80">x</div>',
      '<div className="w-[200px]">x</div>',
      '<div className="w-64">x</div>',
    ]
    for (const f of ok) expect(scan(`const a = ${f}`), f).toEqual([])
  })
})

describe('Design OS app.css rules', () => {
  const css = read(resolve(__dirname, 'app.css'))
  const colors = readColors()
  const step = (spec: string) => `--color-${spec}`
  const flat = css.replace(/\s+/g, ' ')
  const has = (text: string) => expect(flat.includes(text), `app.css lacks: ${text}`).toBe(true)
  const hasRe = (re: RegExp) => expect(re.test(flat), `app.css lacks a match for ${re}`).toBe(true)

  it('uses a class-based dark variant', () => {
    has('@custom-variant dark (&:where(.dark, .dark *));')
  })

  it('draws the focus outline in the focusRing colours, solid inverse outline included', () => {
    has(`:focus-visible { outline: 2px solid var(${step(colors.roles.light.focusRing as string)}); outline-offset: 2px;`)
    hasRe(new RegExp(`:focus-visible \\{[^}]*@variant dark \\{ outline-color: var\\(${step(colors.roles.dark.focusRing as string)}\\); \\}`))
    hasRe(/\[data-inverse\] :focus-visible \{ outline-color: var\(--color-indigo-400\); \}/)
  })

  it('colours placeholders by the placeholder role', () => {
    has(`::placeholder { color: var(${step(colors.roles.light.placeholder as string)});`)
    has(`@variant dark { ::placeholder { color: var(${step(colors.roles.dark.placeholder as string)}); } }`)
  })

  it('stops transitions and animations with reduced motion, spinners excepted', () => {
    hasRe(/@media \(prefers-reduced-motion: reduce\) \{ \*:not\(\.animate-spin\), ::before, ::after \{[^}]*animation-duration: 0\.01ms !important;[^}]*animation-iteration-count: 1 !important;[^}]*transition-duration: 0\.01ms !important;/)
  })

  it('reserves space and scroll padding for the fixed bottom bars', () => {
    const rem = (selector: string) => {
      const block = flat.match(new RegExp(`${selector.replace(/[[\]().]/g, '\\$&')} \\{([^}]*)\\}`))?.[1] ?? ''
      return ['padding-bottom', 'scroll-padding-bottom'].map((p) => Number(block.match(new RegExp(`${p}: ([\\d.]+)rem`))?.[1] ?? 0))
    }
    expect(rem('main:has([data-bottom-bar])').every((n) => n >= 7), 'main:has([data-bottom-bar]) needs 7rem').toBe(true)
    expect(rem('main:has([data-bottom-bar="tall"])').every((n) => n >= 17), 'main:has([data-bottom-bar="tall"]) needs 17rem').toBe(true)
  })

  it('marks the three bottom bars with data-bottom-bar', () => {
    const problems = ['components/settings/SaveBar.tsx', 'components/model-dashboard/FloatingActionBar.tsx', 'components/model-dashboard/BenchmarkLog.tsx']
      .filter((f) => !/\bdata-bottom-bar\b/.test(read(resolve(__dirname, f))))
    expect(problems.map((f) => `${f}: no data-bottom-bar`)).toEqual([])
    expect(read(resolve(__dirname, 'components/model-dashboard/BenchmarkLog.tsx'))).toContain('data-bottom-bar="tall"')
  })
})
