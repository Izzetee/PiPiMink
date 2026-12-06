import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { OperationProgress } from './OperationProgress'
import type { Operation } from '@/types/model-dashboard'

const base: Operation = {
  type: 'tag',
  status: 'running',
  totalModels: 10,
  completedModels: 3,
  currentModel: 'm1',
  startedAt: '2026-01-01T00:00:00Z',
}

describe('OperationProgress', () => {
  it('exposes the model progress as a progressbar', () => {
    render(<OperationProgress operation={base} />)
    const bar = screen.getByRole('progressbar', { name: 'Models' })
    expect(bar).toHaveAttribute('aria-valuenow', '30')
    expect(bar).toHaveAttribute('aria-valuemin', '0')
    expect(bar).toHaveAttribute('aria-valuemax', '100')
    expect(bar).toHaveAttribute('aria-valuetext', '3 of 10 models')
    expect(screen.queryByRole('progressbar', { name: 'Tasks' })).toBeNull()
  })

  it('exposes the task progress of a benchmark as a second progressbar', () => {
    render(<OperationProgress operation={{ ...base, type: 'benchmark', totalTasks: 8, completedTasks: 2 }} />)
    expect(screen.getByRole('progressbar', { name: 'Tasks' })).toHaveAttribute('aria-valuenow', '25')
  })

  it('has no live region of its own, so polled numbers are not read out', () => {
    render(<OperationProgress operation={base} />)
    expect(screen.queryByRole('status')).toBeNull()
  })
})
