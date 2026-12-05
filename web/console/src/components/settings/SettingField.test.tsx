import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, it, expect, vi } from 'vitest'
import { SettingField } from './SettingField'
import type { Setting } from '@/types/settings'

describe('SettingField toggle', () => {
  it('is a named switch that reports its state and toggles', async () => {
    const onChange = vi.fn()
    const setting: Setting = {
      key: 'SELECTION_CACHE_ENABLED',
      value: false,
      type: 'toggle',
      label: 'Selection cache',
      description: 'Cache routing decisions',
      required: false,
    }
    render(<SettingField setting={setting} onChange={onChange} />)

    const toggle = screen.getByRole('switch', { name: 'Selection cache' })
    expect(toggle).toHaveAttribute('aria-checked', 'false')

    await userEvent.click(toggle)
    expect(onChange).toHaveBeenCalledWith('SELECTION_CACHE_ENABLED', true)
  })
})
