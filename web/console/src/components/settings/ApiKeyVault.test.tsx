import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { vi, describe, it, expect } from 'vitest'
import { ApiKeyVault } from './ApiKeyVault'

const providerOptions = [{ id: 'p1', name: 'openai', apiKeyEnvVars: ['OPENAI_API_KEY'], models: [] }]

describe('ApiKeyVault add dialog', () => {
  it('names the env-var picker and closes the list with Escape before the dialog', async () => {
    const user = userEvent.setup()
    render(<ApiKeyVault apiKeys={[]} providerOptions={providerOptions} onAdd={vi.fn()} />)
    await user.click(screen.getAllByRole('button', { name: /Add/ })[0]!)

    const picker = screen.getByRole('button', { name: 'Environment Variable OPENAI_API_KEY' })
    expect(picker).toHaveFocus()

    await user.click(picker)
    expect(screen.getByRole('button', { name: /^OPENAI_API_KEY\s*openai/ })).toBeInTheDocument()
    await user.keyboard('{Escape}')
    expect(screen.queryByRole('button', { name: /^OPENAI_API_KEY\s*openai/ })).toBeNull()
    expect(screen.getByRole('dialog', { name: 'Add API Key' })).toBeInTheDocument()
    expect(picker).toHaveFocus()

    await user.keyboard('{Escape}')
    expect(screen.queryByRole('dialog')).toBeNull()
  })
})
