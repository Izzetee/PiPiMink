import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { ModelDashboard } from './ModelDashboard'
import type { DashboardStats, Operation } from '@/types/model-dashboard'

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
