import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, it, expect } from 'vitest'
import { TimeRangeSelector } from './TimeRangeSelector'

const pressed = (name: string) => screen.getByRole('button', { name }).getAttribute('aria-pressed')

describe('TimeRangeSelector', () => {
  it('Time range', async () => {
    const user = userEvent.setup()
    render(<TimeRangeSelector />)
    const group = screen.getByRole('group', { name: 'Time range' })
    for (const name of ['1h', '24h', '7d', '30d', 'Custom']) expect(within(group).getByRole('button', { name })).toHaveAttribute('aria-pressed')
    expect(pressed('24h')).toBe('true')

    await user.click(screen.getByRole('button', { name: '7d' }))
    expect(['1h', '24h', '7d', '30d'].map(pressed)).toEqual(['false', 'false', 'true', 'false'])

    await user.click(screen.getByRole('button', { name: 'Custom' }))
    expect(pressed('Custom')).toBe('true')
    expect(['1h', '24h', '7d', '30d'].map(pressed)).toEqual(['false', 'false', 'false', 'false'])
  })

  it('Pressed state visible without colour', async () => {
    const user = userEvent.setup()
    render(<TimeRangeSelector />)
    const custom = screen.getByRole('button', { name: 'Custom' })
    expect(custom.querySelector('.lucide-check')).toBeNull()
    await user.click(custom)
    expect(custom.querySelector('.lucide-check')).not.toBeNull()
    expect(custom.querySelector('.lucide-calendar')).toBeNull()
  })

  it('names the date fields of the custom range', async () => {
    const user = userEvent.setup()
    render(<TimeRangeSelector />)
    await user.click(screen.getByRole('button', { name: 'Custom' }))
    expect(screen.getByLabelText('Start date')).toHaveAttribute('type', 'date')
    expect(screen.getByLabelText('End date')).toHaveAttribute('type', 'date')
  })
})
