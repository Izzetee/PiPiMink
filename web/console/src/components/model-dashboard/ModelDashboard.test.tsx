import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { ModelDashboard } from './ModelDashboard'
import type { DashboardStats, Model, Operation } from '@/types/model-dashboard'

const stats: DashboardStats = { total: 0, enabled: 0, taggedAndEnabled: 0, disabled: 0, discovered: 0, benchmarked: 0 }
const op: Operation = {
  type: 'tag',
  status: 'running',
  totalModels: 4,
  completedModels: 1,
  currentModel: 'm1',
  startedAt: '2026-01-01T00:00:00Z',
}

const ui = (activeOperation: Operation | null) => (
  <ModelDashboard stats={stats} models={[]} activeOperation={activeOperation} expandedModelBenchmarks={null} />
)

describe('ModelDashboard operation status', () => {
  it('keeps one status element mounted and announces start, end and failure', () => {
    const { rerender } = render(ui(null))
    const status = screen.getByRole('status')
    expect(status).toHaveTextContent('')

    rerender(ui(op))
    expect(screen.getByRole('status')).toBe(status)
    expect(status).toHaveTextContent('Tagging models')

    rerender(ui({ ...op, status: 'completed' }))
    expect(screen.getByRole('status')).toBe(status)
    expect(status).toHaveTextContent('Tagging models finished')

    rerender(ui({ ...op, status: 'failed' }))
    expect(status).toHaveTextContent('Tagging models failed')

    rerender(ui(null))
    expect(status).toHaveTextContent('')
  })
})

const model = (id: string, name: string, provider: string, extra: Partial<Model> = {}): Model => ({
  id, name, provider, status: 'tagged', enabled: true, hasReasoning: false,
  tags: { strengths: [], weaknesses: [] }, benchmarkScores: {}, avgResponseTime: null, updatedAt: '2026-01-01T00:00:00Z', ...extra,
})

function dashboard(models: Model[], onExpandModel = vi.fn()) {
  render(<ModelDashboard stats={stats} models={models} activeOperation={null} expandedModelBenchmarks={null} onExpandModel={onExpandModel} />)
  return { onExpandModel }
}

describe('ModelDashboard controls', () => {
  it('names the fields without a visible label', () => {
    dashboard([model('m1', 'gpt-4o', 'openai')])
    expect(screen.getByRole('textbox', { name: 'Search models or providers' })).toBeInTheDocument()
    expect(screen.getByRole('checkbox', { name: 'Select all models' })).toBeInTheDocument()
    expect(screen.getByRole('checkbox', { name: 'Select gpt-4o' })).toBeInTheDocument()
  })

  it('Models filter', async () => {
    const user = userEvent.setup()
    dashboard([model('m1', 'gpt-4o', 'openai')])
    const group = screen.getByRole('group', { name: 'Status filter' })
    const filter = (name: string) => within(group).getByRole('button', { name })
    const card = (name: RegExp) => screen.getByRole('button', { name })
    expect(filter('All')).toHaveAttribute('aria-pressed', 'true')
    expect(card(/Total$/)).toHaveAttribute('aria-pressed', 'true')

    await user.click(filter('Disabled'))
    expect(filter('Disabled')).toHaveAttribute('aria-pressed', 'true')
    expect(card(/\d Disabled$/)).toHaveAttribute('aria-pressed', 'true')
    expect(filter('All')).toHaveAttribute('aria-pressed', 'false')
    expect(card(/Total$/)).toHaveAttribute('aria-pressed', 'false')
  })

  it('Pressed state visible without colour', async () => {
    const user = userEvent.setup()
    dashboard([model('m1', 'gpt-4o', 'openai')])
    const group = screen.getByRole('group', { name: 'Status filter' })
    await user.click(within(group).getByRole('button', { name: 'Disabled' }))
    expect(within(group).getByRole('button', { name: 'Disabled' }).querySelector('.lucide-check')).not.toBeNull()
    expect(within(group).getByRole('button', { name: 'All' }).querySelector('.lucide-check')).toBeNull()
    expect(screen.getByRole('button', { name: /\d Disabled$/ }).querySelector('span.rounded-full')).not.toBeNull()
    expect(screen.getByRole('button', { name: /Total$/ }).querySelector('span.rounded-full')).toBeNull()
  })

  it('Reasoning column', () => {
    dashboard([model('m1', 'gpt-4o', 'openai', { hasReasoning: true })])
    const headers = screen.getAllByRole('columnheader')
    const index = headers.findIndex((h) => h.textContent === 'Reasoning')
    expect(screen.getByRole('columnheader', { name: 'Reasoning' })).toBe(headers[index])
    const row = screen.getByRole('button', { name: 'gpt-4o' }).closest('tr')!
    expect(within(row).getAllByRole('cell')[index]).toHaveTextContent('Yes')
  })

  it('Model table', async () => {
    const user = userEvent.setup()
    dashboard([model('b', 'b-model', 'z-provider'), model('a', 'a-model', 'y-provider')])
    const header = (name: string) => screen.getByRole('columnheader', { name })
    expect(header('Model')).toHaveAttribute('aria-sort', 'ascending')

    screen.getByRole('button', { name: 'Provider' }).focus()
    await user.keyboard('{Enter}')
    expect(header('Provider')).toHaveAttribute('aria-sort', 'ascending')
    expect(header('Model')).not.toHaveAttribute('aria-sort')
    await user.keyboard('{Enter}')
    expect(header('Provider')).toHaveAttribute('aria-sort', 'descending')
  })

  it('Keyboard expansion', async () => {
    const user = userEvent.setup()
    const { onExpandModel } = dashboard([model('m1', 'gpt-4o', 'openai')])
    const button = screen.getByRole('button', { name: 'gpt-4o' })
    button.focus()
    await user.keyboard('{Enter}')
    expect(button).toHaveAttribute('aria-expanded', 'true')
    expect(screen.getByRole('tab', { name: 'Overview' })).toBeInTheDocument()
    expect(button.getAttribute('aria-controls')).toBe(screen.getByRole('tab', { name: 'Overview' }).closest('tr')!.id)
    expect(onExpandModel).toHaveBeenCalledWith('m1')

    await user.keyboard('{Enter}')
    expect(button).toHaveAttribute('aria-expanded', 'false')
    expect(screen.queryByRole('tab', { name: 'Overview' })).toBeNull()
  })
})
