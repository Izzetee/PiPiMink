import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, it, expect } from 'vitest'
import { BenchmarkLog } from './BenchmarkLog'
import type { LogEntry } from '@/types/model-dashboard'

const entries: LogEntry[] = [{ model: 'm1', task: 't1', category: 'coding', score: 0.9, ok: true }]

describe('BenchmarkLog', () => {
  it('has a named minimise button that shows the minimised log', async () => {
    const user = userEvent.setup()
    render(<BenchmarkLog logEntries={entries} />)
    await user.click(screen.getByRole('button', { name: 'Minimize benchmark log' }))
    expect(screen.getByText('1 tasks completed')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Minimize benchmark log' })).toBeNull()
  })
})
