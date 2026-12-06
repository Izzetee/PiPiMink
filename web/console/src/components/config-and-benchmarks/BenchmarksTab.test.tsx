import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { vi, describe, it, expect } from 'vitest'
import { BenchmarksTab } from './BenchmarksTab'

function setup() {
  render(<main tabIndex={-1}><BenchmarksTab tasks={[]} results={[]} scoreMatrix={[]} onCreateTask={vi.fn()} /></main>)
}

describe('BenchmarksTab inline task form', () => {
  it('takes focus on its first field and returns it to New Task on Cancel', async () => {
    const user = userEvent.setup()
    setup()
    await user.click(screen.getByRole('button', { name: 'New Task' }))

    const form = screen.getByRole('heading', { name: 'New Benchmark Task' }).closest('form')!
    expect(within(form).getAllByRole('textbox')[0]).toHaveFocus()

    await user.click(within(form).getByRole('button', { name: 'Cancel' }))
    expect(screen.queryByRole('heading', { name: 'New Benchmark Task' })).toBeNull()
    expect(screen.getByRole('button', { name: 'New Task' })).toHaveFocus()
  })
})
