import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { vi, describe, it, expect } from 'vitest'
import { ApiKeyVault } from './ApiKeyVault'

const providerOptions = [{ id: 'p1', name: 'openai', apiKeyEnvVars: ['OPENAI_API_KEY'], models: [] }]

describe('ApiKeyVault add dialog', () => {
  it('Environment variable select', async () => {
    const user = userEvent.setup()
    render(<ApiKeyVault apiKeys={[]} providerOptions={providerOptions} onAdd={vi.fn()} />)
    const opener = screen.getAllByRole('button', { name: /Add/ })[0]!
    await user.click(opener)

    const select = screen.getByRole('combobox', { name: 'Environment Variable' })
    expect(select).toHaveFocus()
    const options = within(select).getAllByRole('option').filter((o) => !(o as HTMLOptionElement).disabled)
    expect(options.map((o) => o.textContent)).toEqual(['OPENAI_API_KEY (openai)'])

    await user.keyboard('{Escape}')
    expect(screen.queryByRole('dialog')).toBeNull()
    expect(opener).toHaveFocus()
  })
})
