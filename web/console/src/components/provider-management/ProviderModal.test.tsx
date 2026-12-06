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
})
