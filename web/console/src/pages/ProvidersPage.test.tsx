import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { vi, describe, it, expect, beforeEach, afterEach } from 'vitest'
import { ProvidersPage } from './ProvidersPage'
import { getApiKey } from '@/api'

describe('ProvidersPage key prompt (OAuth off)', () => {
  let accepted = ''
  beforeEach(() => {
    localStorage.clear()
    accepted = ''
    vi.spyOn(globalThis, 'fetch').mockImplementation((input, init) => {
      const key = (init?.headers as Record<string, string> | undefined)?.['X-API-Key']
      const ok = String(input) === '/providers' && key && key === accepted
      return Promise.resolve(new Response(JSON.stringify(ok ? [] : { error: 'unauthorized' }), { status: ok ? 200 : 401 }))
    })
  })
  afterEach(() => vi.restoreAllMocks())

  it('offers a replacement key after the stored key is rejected, without a reload', async () => {
    const user = userEvent.setup()
    localStorage.setItem('pipimink-api-key', 'stale-key')
    const before = window.location.href

    render(<ProvidersPage />)

    expect(await screen.findByText('Admin API key required')).toBeInTheDocument()
    expect(getApiKey()).toBe('')
    expect(window.location.href).toBe(before)

    accepted = 'new-key'
    await user.type(screen.getByPlaceholderText('Enter API key...'), 'new-key')
    await user.click(screen.getByRole('button', { name: 'Save' }))
    expect(getApiKey()).toBe('new-key')
    expect(screen.queryByText('Admin API key required')).toBeNull()
  })

  it('Skip hides the prompt', async () => {
    const user = userEvent.setup()
    localStorage.setItem('pipimink-api-key', 'stale-key')
    render(<ProvidersPage />)
    await screen.findByText('Admin API key required')
    await user.click(screen.getByRole('button', { name: 'Skip' }))
    expect(screen.queryByText('Admin API key required')).toBeNull()
  })
})
