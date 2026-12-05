/// <reference types="node" />
// Keeps product/ (Design OS files) in step with the console code and theme.
import { existsSync, readFileSync, readdirSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, it, expect } from 'vitest'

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
