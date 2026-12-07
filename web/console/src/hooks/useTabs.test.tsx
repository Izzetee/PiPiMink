import { useState } from 'react'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, it, expect } from 'vitest'
import { useTabs } from './useTabs'

function Demo({ ids, initial }: { ids: string[]; initial: string }) {
  const [selected, setSelected] = useState(initial)
  const { current, listProps, tabProps, panelProps } = useTabs(ids, selected, setSelected, 'Demo tabs')
  return (
    <>
      <div {...listProps}>
        {ids.map((id) => (
          <button key={id} {...tabProps(id)}>
            {id}
          </button>
        ))}
      </div>
      <div {...panelProps}>Content {current}</div>
    </>
  )
}

const tab = (name: string) => screen.getByRole('tab', { name })

describe('useTabs', () => {
  it('Roles and state', () => {
    render(<Demo ids={['One', 'Two', 'Three']} initial="One" />)
    expect(screen.getByRole('tablist', { name: 'Demo tabs' })).toBeInTheDocument()
    expect(tab('One')).toHaveAttribute('aria-selected', 'true')
    expect(tab('One')).toHaveAttribute('tabIndex', '0')
    for (const name of ['Two', 'Three']) {
      expect(tab(name)).toHaveAttribute('aria-selected', 'false')
      expect(tab(name)).toHaveAttribute('tabIndex', '-1')
      expect(tab(name)).not.toHaveAttribute('aria-controls')
    }
    const panels = screen.getAllByRole('tabpanel')
    expect(panels).toHaveLength(1)
    expect(screen.getByRole('tabpanel', { name: 'One' })).toBe(panels[0])
    expect(tab('One')).toHaveAttribute('aria-controls', panels[0]!.id)
  })

  it('Arrow keys, Home and End', async () => {
    const user = userEvent.setup()
    render(<Demo ids={['One', 'Two', 'Three']} initial="One" />)
    tab('One').focus()
    for (const [key, name] of [['{ArrowLeft}', 'Three'], ['{Home}', 'One'], ['{End}', 'Three'], ['{ArrowRight}', 'One']] as const) {
      await user.keyboard(key)
      expect(tab(name)).toHaveAttribute('aria-selected', 'true')
      expect(tab(name)).toHaveFocus()
      expect(screen.getByRole('tabpanel', { name })).toHaveTextContent(`Content ${name}`)
    }
  })

  it('selects a tab on click', async () => {
    const user = userEvent.setup()
    render(<Demo ids={['One', 'Two']} initial="One" />)
    await user.click(tab('Two'))
    expect(tab('Two')).toHaveAttribute('aria-selected', 'true')
  })

  it('Selected tab removed', () => {
    const { rerender } = render(<Demo ids={['One', 'Two', 'Three']} initial="Three" />)
    rerender(<Demo ids={['One', 'Two']} initial="Three" />)
    expect(tab('One')).toHaveAttribute('aria-selected', 'true')
    expect(tab('One')).toHaveAttribute('tabIndex', '0')
    expect(screen.getByRole('tabpanel', { name: 'One' })).toBeInTheDocument()
  })
})
