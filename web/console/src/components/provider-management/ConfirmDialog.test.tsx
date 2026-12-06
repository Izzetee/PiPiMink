import { useState } from 'react'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { vi, describe, it, expect } from 'vitest'
import { ConfirmDialog } from './ConfirmDialog'

function Demo({ onConfirm, onCancel }: { onConfirm: () => void; onCancel: () => void }) {
  const [open, setOpen] = useState(false)
  return (
    <>
      <button onClick={() => setOpen(true)}>Ask</button>
      {open && (
        <ConfirmDialog
          title="Delete provider"
          message="This removes openai."
          variant="danger"
          onConfirm={onConfirm}
          onCancel={() => { onCancel(); setOpen(false) }}
        />
      )}
    </>
  )
}

describe('ConfirmDialog', () => {
  it('is a named, described modal alert dialog with focus on Cancel', async () => {
    const user = userEvent.setup()
    render(<Demo onConfirm={vi.fn()} onCancel={vi.fn()} />)
    await user.click(screen.getByRole('button', { name: 'Ask' }))

    const dialog = screen.getByRole('alertdialog', { name: 'Delete provider' })
    expect(dialog).toHaveAttribute('aria-modal', 'true')
    expect(dialog).toHaveAccessibleDescription('This removes openai.')
    expect(screen.getByRole('button', { name: 'Cancel' })).toHaveFocus()
  })

  it('Escape cancels once and does not confirm', async () => {
    const user = userEvent.setup()
    const onConfirm = vi.fn()
    const onCancel = vi.fn()
    render(<Demo onConfirm={onConfirm} onCancel={onCancel} />)
    await user.click(screen.getByRole('button', { name: 'Ask' }))
    await user.keyboard('{Escape}')

    expect(onCancel).toHaveBeenCalledTimes(1)
    expect(onConfirm).not.toHaveBeenCalled()
    expect(screen.getByRole('button', { name: 'Ask' })).toHaveFocus()
  })
})
