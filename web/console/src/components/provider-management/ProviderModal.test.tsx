import { useState } from 'react'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { vi, describe, it, expect } from 'vitest'
import { ProviderModal } from './ProviderModal'

function Demo({ onClose }: { onClose: () => void }) {
  const [open, setOpen] = useState(false)
  return (
    <>
      <button onClick={() => setOpen(true)}>Add</button>
      {open && <ProviderModal provider={null} onSave={vi.fn()} onClose={() => { onClose(); setOpen(false) }} />}
    </>
  )
}

describe('ProviderModal', () => {
  it('is a named modal dialog with focus on the first text field', async () => {
    const user = userEvent.setup()
    render(<Demo onClose={vi.fn()} />)
    await user.click(screen.getByRole('button', { name: 'Add' }))

    expect(screen.getByRole('dialog', { name: 'Add Provider' })).toHaveAttribute('aria-modal', 'true')
    expect(screen.getAllByRole('textbox')[0]).toHaveFocus()
    expect(screen.getByRole('textbox', { name: /^Name/ })).toHaveFocus()
    expect(screen.getByRole('button', { name: 'Close' })).toBeInTheDocument()
  })

  it('Escape closes and returns focus to the opener', async () => {
    const user = userEvent.setup()
    const onClose = vi.fn()
    render(<Demo onClose={onClose} />)
    await user.click(screen.getByRole('button', { name: 'Add' }))
    await user.keyboard('{Escape}')

    expect(onClose).toHaveBeenCalledTimes(1)
    expect(screen.getByRole('button', { name: 'Add' })).toHaveFocus()
  })

  it('Visible label names its field', () => {
    render(<ProviderModal provider={null} onSave={vi.fn()} onClose={vi.fn()} />)
    expect(screen.getByRole('textbox', { name: 'Name' })).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Type' })).toBeInTheDocument()
    for (const name of ['Base URL', 'API Key Environment Variable', 'Timeout']) expect(screen.getByRole('textbox', { name })).toBeInTheDocument()
    expect(screen.getByRole('spinbutton', { name: 'Rate Limit (seconds)' })).toBeInTheDocument()
  })

  it('Hint', () => {
    render(<ProviderModal provider={null} onSave={vi.fn()} onClose={vi.fn()} />)
    expect(screen.getByRole('textbox', { name: 'API Key Environment Variable' })).toHaveAccessibleDescription(
      'Name of the environment variable holding the API key. Leave empty if none required.',
    )
  })

  it('Required fields', () => {
    render(<ProviderModal provider={null} onSave={vi.fn()} onClose={vi.fn()} />)
    expect(screen.getByRole('textbox', { name: 'Name' })).toBeRequired()
    expect(screen.getByRole('textbox', { name: 'Base URL' })).toBeRequired()
    expect(screen.getByRole('textbox', { name: 'Timeout' })).not.toBeRequired()
    expect(screen.queryByRole('textbox', { name: /\*/ })).toBeNull()
  })
})
