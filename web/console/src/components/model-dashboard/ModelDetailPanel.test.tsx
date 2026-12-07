import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { vi, describe, it, expect } from 'vitest'
import { ModelDetailPanel } from './ModelDetailPanel'
import type { Model } from '@/types/model-dashboard'

const model: Model = {
  id: 'm1', name: 'gpt-x', provider: 'openai', status: 'enabled', enabled: true, hasReasoning: false,
  tags: { strengths: ['code'], weaknesses: [] }, benchmarkScores: {}, avgResponseTime: null, updatedAt: '2026-01-01T00:00:00Z',
}

function setup() {
  const onResetModel = vi.fn()
  const onDeleteModel = vi.fn()
  render(
    <main tabIndex={-1} data-testid="main">
      <table>
        <tbody>
          <ModelDetailPanel model={model} benchmarks={null} onResetModel={onResetModel} onDeleteModel={onDeleteModel} />
        </tbody>
      </table>
    </main>,
  )
  return { onResetModel, onDeleteModel }
}

describe('ModelDetailPanel row', () => {
  it('puts the id on the detail row for the row button aria-controls', () => {
    render(<table><tbody><ModelDetailPanel id="detail-m1" model={model} benchmarks={null} /></tbody></table>)
    expect(screen.getByRole('button', { name: 'Reset Model' }).closest('tr')).toHaveAttribute('id', 'detail-m1')
  })
})

describe('ModelDetailPanel inline confirmations', () => {
  it('reset: focus on Cancel inside the named group, then back on Reset Model', async () => {
    const user = userEvent.setup()
    setup()
    await user.click(screen.getByRole('button', { name: 'Reset Model' }))

    const group = screen.getByRole('group', { name: 'Reset all data?' })
    expect(within(group).getByRole('button', { name: 'Cancel' })).toHaveFocus()

    await user.click(within(group).getByRole('button', { name: 'Cancel' }))
    expect(screen.getByRole('button', { name: 'Reset Model' })).toHaveFocus()
  })

  it('confirmed reset calls back and returns focus to Reset Model', async () => {
    const user = userEvent.setup()
    const { onResetModel } = setup()
    await user.click(screen.getByRole('button', { name: 'Reset Model' }))
    await user.click(screen.getByRole('button', { name: 'Confirm' }))
    expect(onResetModel).toHaveBeenCalledWith('m1')
    expect(screen.getByRole('button', { name: 'Reset Model' })).toHaveFocus()
  })

  it('delete: Cancel focus, then back on Delete Model', async () => {
    const user = userEvent.setup()
    setup()
    await user.click(screen.getByRole('button', { name: 'Delete Model' }))
    const group = screen.getByRole('group', { name: 'Delete permanently?' })
    expect(within(group).getByRole('button', { name: 'Cancel' })).toHaveFocus()
    await user.click(within(group).getByRole('button', { name: 'Cancel' }))
    expect(screen.getByRole('button', { name: 'Delete Model' })).toHaveFocus()
  })

  it('confirmed deletion calls back and focuses the page content', async () => {
    const user = userEvent.setup()
    const { onDeleteModel } = setup()
    await user.click(screen.getByRole('button', { name: 'Delete Model' }))
    await user.click(screen.getByRole('button', { name: 'Confirm' }))
    expect(onDeleteModel).toHaveBeenCalledWith('m1')
    expect(screen.getByTestId('main')).toHaveFocus()
  })
})
