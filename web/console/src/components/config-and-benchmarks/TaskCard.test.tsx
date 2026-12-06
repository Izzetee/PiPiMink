import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { vi, describe, it, expect } from 'vitest'
import { TaskCard } from './TaskCard'
import type { BenchmarkTask } from '@/types/config-and-benchmarks'

const task: BenchmarkTask = {
  id: 't1', name: 'Summarize', category: 'summarization', prompt: 'Summarize this', scoringMethod: 'llm-judge',
  judgeCriteria: null, expectedAnswer: null, judgeStrictness: 3, enabled: true, builtin: false, resultCount: 0,
}

describe('TaskCard delete confirmation', () => {
  it('moves focus to Cancel in a named group and back to the trigger', async () => {
    const user = userEvent.setup()
    render(<TaskCard task={task} results={[]} isExpanded={false} onExpand={vi.fn()} onDelete={vi.fn()} />)
    await user.click(screen.getByRole('button', { name: 'Delete Summarize' }))

    const group = screen.getByRole('group', { name: 'Delete Summarize?' })
    expect(within(group).getByRole('button', { name: 'Cancel' })).toHaveFocus()

    await user.click(within(group).getByRole('button', { name: 'Cancel' }))
    expect(screen.getByRole('button', { name: 'Delete Summarize' })).toHaveFocus()
  })

  it('a confirmed deletion focuses the page content', async () => {
    const user = userEvent.setup()
    const onDelete = vi.fn()
    render(<main tabIndex={-1} data-testid="main"><TaskCard task={task} results={[]} isExpanded={false} onExpand={vi.fn()} onDelete={onDelete} /></main>)
    await user.click(screen.getByRole('button', { name: 'Delete Summarize' }))
    await user.click(screen.getByRole('button', { name: 'Confirm' }))
    expect(onDelete).toHaveBeenCalledTimes(1)
    expect(screen.getByTestId('main')).toHaveFocus()
  })
})
