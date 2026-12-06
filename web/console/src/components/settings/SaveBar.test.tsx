import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { SaveBar } from './SaveBar'
import type { PendingChange } from '@/types/settings'

const change = (key: string): PendingChange => ({ key, category: 'apiKeys', previousValue: 'a', newValue: 'b' })

describe('SaveBar status', () => {
  it('keeps one status element mounted with the number of unsaved changes', () => {
    const { rerender } = render(<SaveBar pendingChanges={[change('A'), change('B')]} />)
    const status = screen.getByRole('status')
    expect(status).toHaveTextContent('2 unsaved changes')

    rerender(<SaveBar pendingChanges={[]} />)
    expect(screen.getByRole('status')).toBe(status)
    expect(status).toHaveTextContent('No unsaved changes')
    expect(screen.queryByRole('button', { name: 'Save Changes' })).toBeNull()
  })

  it('uses the singular for one change', () => {
    render(<SaveBar pendingChanges={[change('A')]} />)
    expect(screen.getByRole('status')).toHaveTextContent('1 unsaved change')
  })
})
