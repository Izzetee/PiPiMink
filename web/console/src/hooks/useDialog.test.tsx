import { StrictMode, useRef, useState } from 'react'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { vi, describe, it, expect } from 'vitest'
import { useDialog } from './useDialog'

function Dlg({ onClose, onRemoveOpener, handleEscape }: { onClose: () => void; onRemoveOpener?: () => void; handleEscape?: boolean }) {
  const ref = useRef<HTMLDivElement>(null)
  useDialog(ref, onClose)
  return (
    <div ref={ref} role="dialog" aria-label="Demo">
      <button>First</button>
      <input
        aria-label="Field"
        onKeyDown={(e) => { if (handleEscape && e.key === 'Escape') e.preventDefault() }}
      />
      <button data-autofocus>Second</button>
      <button onClick={onRemoveOpener}>Last</button>
    </div>
  )
}

function Demo({ handleEscape, onClose = () => {} }: { handleEscape?: boolean; onClose?: () => void }) {
  const [open, setOpen] = useState(false)
  const [showOpener, setShowOpener] = useState(true)
  const close = () => { onClose(); setOpen(false) }
  return (
    <main tabIndex={-1} data-testid="main">
      {showOpener && <button onClick={() => setOpen(true)}>Open</button>}
      <button>Outside</button>
      {open && (
        <Dlg
          onClose={close}
          handleEscape={handleEscape}
          onRemoveOpener={() => { setShowOpener(false); setOpen(false) }}
        />
      )}
    </main>
  )
}

describe('useDialog', () => {
  it('moves focus to the data-autofocus element on open', async () => {
    const user = userEvent.setup()
    render(<Demo />)
    await user.click(screen.getByRole('button', { name: 'Open' }))
    expect(screen.getByRole('button', { name: 'Second' })).toHaveFocus()
  })

  it('keeps focus inside with Tab and Shift+Tab', async () => {
    const user = userEvent.setup()
    render(<Demo />)
    await user.click(screen.getByRole('button', { name: 'Open' }))
    screen.getByRole('button', { name: 'Last' }).focus()

    await user.tab()
    expect(screen.getByRole('button', { name: 'First' })).toHaveFocus()
    await user.tab({ shift: true })
    expect(screen.getByRole('button', { name: 'Last' })).toHaveFocus()
  })

  it('Escape closes and returns focus to the opener', async () => {
    const user = userEvent.setup()
    const onClose = vi.fn()
    render(<Demo onClose={onClose} />)
    await user.click(screen.getByRole('button', { name: 'Open' }))
    await user.keyboard('{Escape}')
    expect(onClose).toHaveBeenCalledTimes(1)
    expect(screen.queryByRole('dialog')).toBeNull()
    expect(screen.getByRole('button', { name: 'Open' })).toHaveFocus()
  })

  it('stays open when an inner element handled Escape', async () => {
    const user = userEvent.setup()
    const onClose = vi.fn()
    render(<Demo handleEscape onClose={onClose} />)
    await user.click(screen.getByRole('button', { name: 'Open' }))
    screen.getByRole('textbox', { name: 'Field' }).focus()
    await user.keyboard('{Escape}')
    expect(onClose).not.toHaveBeenCalled()
    expect(screen.getByRole('dialog')).toBeInTheDocument()
  })

  it('focuses main when the opener is gone', async () => {
    const user = userEvent.setup()
    render(<Demo />)
    await user.click(screen.getByRole('button', { name: 'Open' }))
    await user.click(screen.getByRole('button', { name: 'Last' }))
    expect(screen.queryByRole('dialog')).toBeNull()
    expect(screen.queryByRole('button', { name: 'Open' })).toBeNull()
    expect(screen.getByTestId('main')).toHaveFocus()
  })

  it('keeps initial focus under StrictMode', async () => {
    const user = userEvent.setup()
    render(<StrictMode><Demo /></StrictMode>)
    await user.click(screen.getByRole('button', { name: 'Open' }))
    expect(screen.getByRole('button', { name: 'Second' })).toHaveFocus()
  })

  it('does not steal focus from a form that replaces the dialog', async () => {
    const user = userEvent.setup()
    function Swap() {
      const [which, setWhich] = useState<'none' | 'a' | 'b'>('none')
      return (
        <main tabIndex={-1}>
          <button onClick={() => setWhich('a')}>Open</button>
          {which === 'a' && <Form key="a" onSwitch={() => setWhich('b')} />}
          {which === 'b' && <Form key="b" autoFocusField />}
        </main>
      )
    }
    function Form({ onSwitch, autoFocusField }: { onSwitch?: () => void; autoFocusField?: boolean }) {
      const ref = useRef<HTMLDivElement>(null)
      useDialog(ref, () => {})
      return (
        <div ref={ref} role="dialog" aria-label="Form">
          <button onClick={onSwitch}>Switch</button>
          {autoFocusField && <input aria-label="Field B" autoFocus />}
        </div>
      )
    }
    render(<StrictMode><Swap /></StrictMode>)
    await user.click(screen.getByRole('button', { name: 'Open' }))
    await user.click(screen.getByRole('button', { name: 'Switch' }))
    expect(screen.getByRole('textbox', { name: 'Field B' })).toHaveFocus()
  })
})
