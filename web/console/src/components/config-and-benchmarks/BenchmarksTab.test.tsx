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

  it('finds the task form fields by their labels', async () => {
    const user = userEvent.setup()
    setup()
    await user.click(screen.getByRole('button', { name: 'New Task' }))

    expect(screen.getByRole('combobox', { name: 'Category' })).toBeInTheDocument() // input with a datalist
    for (const name of ['Task Name', 'Prompt', 'Criterion 1 name', 'Criterion 1 description']) expect(screen.getByRole('textbox', { name })).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Scoring Method' })).toHaveAccessibleDescription('Scored by an LLM evaluator using structured criteria')
    expect(screen.getByRole('slider', { name: 'Judge Strictness (1–5)' })).toHaveAccessibleDescription(/^How harshly the LLM judge grades/)
    expect(screen.getByRole('group', { name: 'Judge Criteria' })).toBeInTheDocument()
  })

  it('Task status', async () => {
    const user = userEvent.setup()
    setup()
    await user.click(screen.getByRole('button', { name: 'New Task' }))

    const status = screen.getByRole('switch', { name: 'Status Enabled' })
    expect(status).toBeChecked()
    expect(status).toHaveTextContent('Enabled')
    await user.click(status)
    expect(status).not.toBeChecked()
    expect(status).toHaveTextContent('Disabled')
  })
})
