import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ReactElement } from 'react'
import { describe, it, expect } from 'vitest'
import { ConfigBenchmarks } from './config-and-benchmarks/ConfigBenchmarks'
import { Settings } from './settings/Settings'
import { AuthAndUsers } from './auth/AuthAndUsers'
import { ModelDetailPanel } from './model-dashboard/ModelDetailPanel'
import { LatencySection } from './analytics/LatencySection'
import type { SettingsMap } from '@/types/settings'
import type { AuthProvider } from '@/types/auth'

const prompts = { systemPrompt: '', userPromptWithSystemRole: '', userPromptWithoutSystemRole: '' }
const settings: SettingsMap = { routing: [], cache: [], database: [], server: [], benchmarking: [], observability: [] }
const oauth: AuthProvider = { id: 'p1', type: 'oauth', name: 'Example SSO', status: 'connected', lastVerified: null, createdAt: null }
const model = {
  id: 'm1', name: 'gpt-x', provider: 'openai', status: 'tagged' as const, enabled: true, hasReasoning: false,
  tags: { strengths: [], weaknesses: [] }, benchmarkScores: {}, avgResponseTime: null, updatedAt: '2026-01-01T00:00:00Z',
}

const bars: { name: string; count: number; ui: ReactElement }[] = [
  {
    name: 'Config sections', count: 2,
    ui: <ConfigBenchmarks benchmarkTasks={[]} benchmarkResults={[]} scoreMatrix={[]} taggingPrompts={prompts} modelTagResults={[]} />,
  },
  { name: 'Settings categories', count: 7, ui: <Settings settings={settings} apiKeys={[]} providerOptions={[]} pendingChanges={[]} /> },
  { name: 'Auth & Users sections', count: 3, ui: <AuthAndUsers authProviders={[]} users={[]} groups={[]} auditLog={[]} /> },
  { name: 'Model details', count: 2, ui: <table><tbody><ModelDetailPanel model={model} benchmarks={null} /></tbody></table> },
  {
    name: 'Latency views', count: 3,
    ui: <LatencySection perModel={[{ modelName: 'gpt-x', avgLatencyMs: 100 }]} timeSeries={[]} percentiles={[]} />,
  },
]

describe('tab bars', () => {
  it.each(bars)('Every tab bar: $name', async ({ name, count, ui }) => {
    const user = userEvent.setup()
    render(ui)
    const tabs = within(screen.getByRole('tablist', { name })).getAllByRole('tab')
    expect(tabs).toHaveLength(count)
    expect(tabs[0]).toHaveAttribute('aria-selected', 'true')

    tabs[0]!.focus()
    await user.keyboard('{ArrowRight}')
    expect(tabs[1]).toHaveAttribute('aria-selected', 'true')
    expect(tabs[1]).toHaveFocus()
    expect(screen.getByRole('tabpanel')).toHaveAccessibleName(tabs[1]!.textContent!.trim())
  })

  it('Selected tab removed', async () => {
    const user = userEvent.setup()
    const ui = (providers: AuthProvider[]) => <AuthAndUsers authProviders={providers} users={[]} groups={[]} auditLog={[]} />
    const { rerender } = render(ui([oauth]))
    await user.click(screen.getByRole('tab', { name: 'Groups' }))
    expect(screen.getByRole('tab', { name: 'Groups' })).toHaveAttribute('aria-selected', 'true')

    rerender(ui([]))
    const first = screen.getByRole('tab', { name: 'Auth Provider' })
    expect(first).toHaveAttribute('aria-selected', 'true')
    expect(first).toHaveAttribute('tabIndex', '0')
    expect(screen.getByRole('tabpanel', { name: 'Auth Provider' })).toBeInTheDocument()
  })

  it('Unsaved changes in a tab name', () => {
    const pendingChanges = [
      { key: 'A', category: 'routing' as const, previousValue: 1, newValue: 2 },
      { key: 'B', category: 'routing' as const, previousValue: 1, newValue: 2 },
    ]
    render(<Settings settings={settings} apiKeys={[]} providerOptions={[]} pendingChanges={pendingChanges} />)
    expect(screen.getByRole('tab', { name: 'Routing (2 unsaved changes)' })).toBeInTheDocument()
  })
})
